package render

// alphaTestGLSL replaces the native hard alpha test (strict-greater discard)
// with alpha to coverage done in the shader: under MSAA the alpha edge,
// sharpened to about one pixel, selects how many samples the fragment covers,
// so foliage, grass and fences are antialiased like geometry edges. Without
// MSAA (gl_NumSamples == 1) it is exactly the original test.
const alphaTestGLSL = `
void alphaTest(float a, float ref) {
 if (gl_NumSamples <= 1 || ref < 0.0) {
  if (a <= ref) discard;
  return;
 }
 float coverage = clamp((a - ref) / max(fwidth(a), 1e-4) + 0.5, 0.0, 1.0);
 int samples = int(coverage * float(gl_NumSamples) + 0.5);
 if (samples <= 0) discard;
 gl_SampleMask[0] = samples >= 32 ? -1 : (1 << samples) - 1;
}
`
