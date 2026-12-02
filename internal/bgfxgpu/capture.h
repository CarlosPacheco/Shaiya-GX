#include <bgfx/c99/bgfx.h>

bgfx_callback_interface_t *gx_callbacks(void);
void gx_capture_request(void);
uint8_t *gx_capture_take(uint32_t *width, uint32_t *height, bool *failed);
void gx_capture_reset(void);
