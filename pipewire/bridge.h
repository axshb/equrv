#ifndef EQURV_BRIDGE_H
#define EQURV_BRIDGE_H
#include <stdint.h>

struct eq_backend;
struct eq_backend *eq_open(void);
void eq_close(struct eq_backend *b);
int eq_iterate(struct eq_backend *b, int timeout_ms);
int eq_load(struct eq_backend *b, const char *args);
int eq_ready(struct eq_backend *b);
int eq_apply(struct eq_backend *b, const float *gains, float preamp);
const char *eq_error(struct eq_backend *b);
#endif
