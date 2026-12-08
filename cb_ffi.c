/*
 * Note: Do NOT include <errno.h> before <clockbound.h>, because clockbound_err
 * has a struct field named `errno`, which collides with the <errno.h> macro.
 */
#include <clockbound.h>
#include <stdint.h>
#include <string.h>

#include "cb_ffi.h"

static void copy_err(const clockbound_err *src, cb_err_info *dst) {
	if (dst == NULL) {
		return;
	}
	memset(dst, 0, sizeof(*dst));
	if (src == NULL) {
		return;
	}
	dst->kind = (int32_t)src->kind;
	dst->sys_errno = (int32_t)src->errno;
	size_t n = sizeof(dst->detail) - 1;
	if (sizeof(src->detail) - 1 < n) {
		n = sizeof(src->detail) - 1;
	}
	memcpy(dst->detail, src->detail, n);
	dst->detail[n] = '\0';
}

void *cb_open(cb_err_info *out_err) {
	clockbound_err err = {0};
	clockbound_ctx *ctx = clockbound_open(&err);
	if (ctx == NULL) {
		copy_err(&err, out_err);
		return NULL;
	}
	return (void *)ctx;
}

void *cb_open_with(const char *cb_shm_path, const char *vmclock_shm_path, cb_err_info *out_err) {
	clockbound_err err = {0};
	clockbound_ctx *ctx = clockbound_open_with(cb_shm_path, vmclock_shm_path, &err);
	if (ctx == NULL) {
		copy_err(&err, out_err);
		return NULL;
	}
	return (void *)ctx;
}

int32_t cb_close(void *ctx, cb_err_info *out_err) {
	if (ctx == NULL) {
		return 0;
	}
	clockbound_err err = {0};
	clockbound_err *res = clockbound_close((clockbound_ctx *)ctx, &err);
	if (res != NULL) {
		copy_err(res, out_err);
		return res->kind != 0 ? (int32_t)res->kind : 1;
	}
	return 0;
}

int32_t cb_now(void *ctx, cb_now_info *out_now, cb_err_info *out_err) {
	if (ctx == NULL || out_now == NULL) {
		if (out_err != NULL) {
			memset(out_err, 0, sizeof(*out_err));
			out_err->kind = (int32_t)CLOCKBOUND_ERR_SEGMENT_NOT_INITIALIZED;
		}
		return (int32_t)CLOCKBOUND_ERR_SEGMENT_NOT_INITIALIZED;
	}

	clockbound_now_result now = {0};
	clockbound_err err = {0};

	clockbound_err *res = clockbound_now((clockbound_ctx *)ctx, &now, &err);
	if (res != NULL) {
		copy_err(res, out_err);
		return res->kind != 0 ? (int32_t)res->kind : 1;
	}

	out_now->earliest_s = (int64_t)now.earliest.tv_sec;
	out_now->earliest_ns = (int64_t)now.earliest.tv_nsec;
	out_now->latest_s = (int64_t)now.latest.tv_sec;
	out_now->latest_ns = (int64_t)now.latest.tv_nsec;
	out_now->status = (int32_t)now.clock_status;
	return 0;
}
