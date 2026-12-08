#ifndef _CB_FFI_H
#define _CB_FFI_H

#include <stdint.h>

#define CB_FFI_DETAIL_SIZE 128

typedef struct cb_err_info {
	int32_t kind;
	int32_t sys_errno;
	char detail[CB_FFI_DETAIL_SIZE];
} cb_err_info;

typedef struct cb_now_info {
	int64_t earliest_s;
	int64_t earliest_ns;
	int64_t latest_s;
	int64_t latest_ns;
	int32_t status;
} cb_now_info;

/* Open a new ClockBound 3.0 context using default SHM paths. */
void *cb_open(cb_err_info *out_err);

/* Open a new ClockBound 3.0 context using custom SHM paths. */
void *cb_open_with(const char *cb_shm_path, const char *vmclock_shm_path, cb_err_info *out_err);

/* Close and deallocate a ClockBound 3.0 context. Returns 0 on success, non-zero on error. */
int32_t cb_close(void *ctx, cb_err_info *out_err);

/* Read a bounded timestamp from a ClockBound 3.0 context. Returns 0 on success, non-zero on error. */
int32_t cb_now(void *ctx, cb_now_info *out_now, cb_err_info *out_err);

#endif // _CB_FFI_H
