#define _GNU_SOURCE
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>
#include <poll.h>
#include <errno.h>
#include <sys/mman.h>
#include <wayland-client.h>

#include "ext-session-lock-v1-client-protocol.h"
#include "wayland_lock.h"

#define MAX_OUTPUTS 16

typedef struct {
    struct wl_output* output;
    uint32_t name;
    struct wl_surface* wl_surface;
    struct ext_session_lock_surface_v1* lock_surface;
    int width;
    int height;
    int configured;
    int shm_fd;
    void* shm_data;
    int shm_size;
    struct wl_shm_pool* pool;
    struct wl_buffer* buffer;
} output_surf_t;

struct lock_ctx {
    struct wl_display* display;
    struct wl_registry* registry;
    struct wl_compositor* compositor;
    struct wl_shm* shm;
    struct ext_session_lock_manager_v1* lock_mgr;
    struct ext_session_lock_v1* lock;
    output_surf_t outputs[MAX_OUTPUTS];
    int output_count;
    int locked;
    int finished;
};

static void destroy_surface_shm(output_surf_t* s) {
    if (s->buffer) { wl_buffer_destroy(s->buffer); s->buffer = NULL; }
    if (s->pool) { wl_shm_pool_destroy(s->pool); s->pool = NULL; }
    if (s->shm_data && s->shm_data != MAP_FAILED) {
        munmap(s->shm_data, s->shm_size);
        s->shm_data = NULL;
    }
    if (s->shm_fd >= 0) { close(s->shm_fd); s->shm_fd = -1; }
    s->shm_size = 0;
}

static void lock_surf_configure(void* data, struct ext_session_lock_surface_v1* surf,
                                uint32_t serial, uint32_t width, uint32_t height) {
    output_surf_t* s = (output_surf_t*)data;
    ext_session_lock_surface_v1_ack_configure(surf, serial);
    if (s->width != (int)width || s->height != (int)height) {
        destroy_surface_shm(s);
        s->width = (int)width;
        s->height = (int)height;
    }
    s->configured = 1;
}

static const struct ext_session_lock_surface_v1_listener lock_surf_listener = {
    .configure = lock_surf_configure,
};

static void session_lock_locked(void* data, struct ext_session_lock_v1* lock) {
    lock_ctx_t* ctx = (lock_ctx_t*)data;
    ctx->locked = 1;
}

static void session_lock_finished(void* data, struct ext_session_lock_v1* lock) {
    lock_ctx_t* ctx = (lock_ctx_t*)data;
    ctx->finished = 1;
}

static const struct ext_session_lock_v1_listener session_lock_listener = {
    .locked = session_lock_locked,
    .finished = session_lock_finished,
};

static void reg_global(void* data, struct wl_registry* reg, uint32_t name,
                       const char* iface, uint32_t version) {
    lock_ctx_t* ctx = (lock_ctx_t*)data;
    if (strcmp(iface, wl_compositor_interface.name) == 0) {
        ctx->compositor = wl_registry_bind(reg, name, &wl_compositor_interface, 4);
    } else if (strcmp(iface, wl_shm_interface.name) == 0) {
        ctx->shm = wl_registry_bind(reg, name, &wl_shm_interface, 1);
    } else if (strcmp(iface, ext_session_lock_manager_v1_interface.name) == 0) {
        ctx->lock_mgr = wl_registry_bind(reg, name, &ext_session_lock_manager_v1_interface, 1);
    } else if (strcmp(iface, wl_output_interface.name) == 0) {
        if (ctx->output_count < MAX_OUTPUTS) {
            output_surf_t* s = &ctx->outputs[ctx->output_count++];
            memset(s, 0, sizeof(*s));
            s->shm_fd = -1;
            s->name = name;
            s->output = wl_registry_bind(reg, name, &wl_output_interface, version < 4 ? version : 4);
        }
    }
}

static void reg_global_remove(void* data, struct wl_registry* reg, uint32_t name) {}

static const struct wl_registry_listener reg_listener = {
    .global = reg_global,
    .global_remove = reg_global_remove,
};

lock_ctx_t* wl_lock_start(void) {
    lock_ctx_t* ctx = calloc(1, sizeof(lock_ctx_t));
    if (!ctx) return NULL;
    for (int i = 0; i < MAX_OUTPUTS; i++) ctx->outputs[i].shm_fd = -1;

    ctx->display = wl_display_connect(NULL);
    if (!ctx->display) { free(ctx); return NULL; }

    ctx->registry = wl_display_get_registry(ctx->display);
    wl_registry_add_listener(ctx->registry, &reg_listener, ctx);
    wl_display_roundtrip(ctx->display);

    if (!ctx->compositor || !ctx->shm || !ctx->lock_mgr || ctx->output_count == 0) {
        wl_lock_finish(ctx);
        return NULL;
    }

    ctx->lock = ext_session_lock_manager_v1_lock(ctx->lock_mgr);
    ext_session_lock_v1_add_listener(ctx->lock, &session_lock_listener, ctx);

    for (int i = 0; i < ctx->output_count; i++) {
        output_surf_t* s = &ctx->outputs[i];
        s->wl_surface = wl_compositor_create_surface(ctx->compositor);
        s->lock_surface = ext_session_lock_v1_get_lock_surface(ctx->lock, s->wl_surface, s->output);
        ext_session_lock_surface_v1_add_listener(s->lock_surface, &lock_surf_listener, s);
    }

    wl_display_roundtrip(ctx->display);
    if (ctx->finished) {
        wl_lock_finish(ctx);
        return NULL;
    }
    return ctx;
}

int wl_lock_poll_and_dispatch(lock_ctx_t* ctx, int timeout_ms) {
    if (!ctx || !ctx->display) return -1;
    while (wl_display_prepare_read(ctx->display) != 0) {
        if (wl_display_dispatch_pending(ctx->display) < 0) return -1;
    }
    if (wl_display_flush(ctx->display) < 0 && errno != EAGAIN) {
        wl_display_cancel_read(ctx->display);
        return -1;
    }
    struct pollfd pfd = { .fd = wl_display_get_fd(ctx->display), .events = POLLIN };
    int ret = poll(&pfd, 1, timeout_ms);
    if (ret > 0) {
        wl_display_read_events(ctx->display);
        wl_display_dispatch_pending(ctx->display);
    } else {
        wl_display_cancel_read(ctx->display);
    }
    return 0;
}

int wl_lock_surface_count(lock_ctx_t* ctx) {
    return ctx ? ctx->output_count : 0;
}

int wl_lock_get_surface_size(lock_ctx_t* ctx, int idx, int* w, int* h) {
    if (!ctx || idx < 0 || idx >= ctx->output_count) return 0;
    output_surf_t* s = &ctx->outputs[idx];
    if (!s->configured || s->width <= 0 || s->height <= 0) return 0;
    *w = s->width;
    *h = s->height;
    return 1;
}

int wl_lock_draw_bgra(lock_ctx_t* ctx, int idx, const uint8_t* bgra, int len) {
    if (!ctx || idx < 0 || idx >= ctx->output_count) return -1;
    output_surf_t* s = &ctx->outputs[idx];
    int needed = s->width * s->height * 4;
    if (!s->configured || len < needed) return -1;

    if (!s->buffer) {
        s->shm_size = needed;
        s->shm_fd = memfd_create("dwyt-shm", MFD_CLOEXEC);
        if (s->shm_fd < 0) return -1;
        if (ftruncate(s->shm_fd, s->shm_size) < 0) return -1;
        s->shm_data = mmap(NULL, s->shm_size, PROT_READ | PROT_WRITE, MAP_SHARED, s->shm_fd, 0);
        if (s->shm_data == MAP_FAILED) return -1;
        s->pool = wl_shm_create_pool(ctx->shm, s->shm_fd, s->shm_size);
        s->buffer = wl_shm_pool_create_buffer(s->pool, 0, s->width, s->height,
                                              s->width * 4, WL_SHM_FORMAT_ARGB8888);
    }
    memcpy(s->shm_data, bgra, needed);
    wl_surface_attach(s->wl_surface, s->buffer, 0, 0);
    wl_surface_damage_buffer(s->wl_surface, 0, 0, s->width, s->height);
    wl_surface_commit(s->wl_surface);
    return 0;
}

int wl_lock_is_finished(lock_ctx_t* ctx) {
    return ctx ? ctx->finished : 1;
}

void wl_lock_finish(lock_ctx_t* ctx) {
    if (!ctx) return;
    if (ctx->lock && !ctx->finished) {
        ext_session_lock_v1_unlock_and_destroy(ctx->lock);
        ctx->lock = NULL;
        wl_display_roundtrip(ctx->display);
    }
    for (int i = 0; i < ctx->output_count; i++) {
        output_surf_t* s = &ctx->outputs[i];
        destroy_surface_shm(s);
        if (s->lock_surface) ext_session_lock_surface_v1_destroy(s->lock_surface);
        if (s->wl_surface) wl_surface_destroy(s->wl_surface);
        if (s->output) wl_output_destroy(s->output);
    }
    if (ctx->lock_mgr) ext_session_lock_manager_v1_destroy(ctx->lock_mgr);
    if (ctx->shm) wl_shm_destroy(ctx->shm);
    if (ctx->compositor) wl_compositor_destroy(ctx->compositor);
    if (ctx->registry) wl_registry_destroy(ctx->registry);
    if (ctx->display) wl_display_disconnect(ctx->display);
    free(ctx);
}
