#ifndef WAYLAND_LOCK_H
#define WAYLAND_LOCK_H

#include <stdint.h>

typedef struct lock_ctx lock_ctx_t;

lock_ctx_t* wl_lock_start(void);
int wl_lock_poll_and_dispatch(lock_ctx_t* ctx, int timeout_ms);
int wl_lock_surface_count(lock_ctx_t* ctx);
int wl_lock_get_surface_size(lock_ctx_t* ctx, int idx, int* w, int* h);
int wl_lock_draw_bgra(lock_ctx_t* ctx, int idx, const uint8_t* bgra, int len);
int wl_lock_is_finished(lock_ctx_t* ctx);
void wl_lock_finish(lock_ctx_t* ctx);

#endif
