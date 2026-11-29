<script>
  // Full-screen WebGL aurora that tints itself to the current accent hue.
  import { onMount } from 'svelte';
  import { app } from '../lib/state.svelte.js';

  let canvas;
  let hue = $derived(app.hue);
  let current = 265;

  const frag = `
precision mediump float;
uniform vec2 r; uniform float t; uniform float h;
vec3 hsl(float hh, float s, float l){ vec3 rgb = clamp(abs(mod(hh*6.0+vec3(0,4,2),6.0)-3.0)-1.0,0.0,1.0); return l + s*(rgb-0.5)*(1.0-abs(2.0*l-1.0)); }
float hash(vec2 p){ return fract(sin(dot(p, vec2(41.3, 289.1))) * 45758.5453); }
float noise(vec2 p){ vec2 i=floor(p), f=fract(p); f=f*f*(3.0-2.0*f);
  return mix(mix(hash(i),hash(i+vec2(1,0)),f.x), mix(hash(i+vec2(0,1)),hash(i+vec2(1,1)),f.x), f.y); }
float fbm(vec2 p){ float v=0.0, a=0.5; for(int i=0;i<5;i++){ v+=a*noise(p); p=p*2.03+vec2(1.7,9.2); a*=0.5; } return v; }
void main(){
  vec2 uv = gl_FragCoord.xy / r; vec2 p = uv * vec2(r.x/r.y, 1.0);
  float tt = t * 0.035;
  float n1 = fbm(p*1.6 + vec2(tt*2.0, -tt));
  float n2 = fbm(p*2.4 - vec2(tt, tt*1.5) + n1*1.4);
  float band = smoothstep(0.25, 0.95, n2) * smoothstep(1.15, 0.1, (1.0 - uv.y) + n1*0.35);
  vec3 c1 = hsl(h/360.0, 0.85, 0.55);
  vec3 c2 = hsl(fract(h/360.0 + 0.16), 0.9, 0.5);
  vec3 c3 = hsl(fract(h/360.0 - 0.12), 0.8, 0.45);
  vec3 col = mix(c1, c2, smoothstep(0.2, 0.8, n1)) ;
  col = mix(col, c3, smoothstep(0.55, 1.0, n2) * 0.6);
  vec3 bg = vec3(0.027, 0.024, 0.05);
  vec3 outc = bg + col * band * 0.75 + col * 0.05;
  float vig = smoothstep(1.4, 0.2, length(uv - vec2(0.5, 0.75)));
  outc *= 0.45 + 0.75 * vig;
  outc += (hash(gl_FragCoord.xy + t) - 0.5) * 0.012; // dither, kills banding
  gl_FragColor = vec4(outc, 1.0);
}`;

  onMount(() => {
    const gl = canvas.getContext('webgl', { antialias: false, alpha: false, powerPreference: 'low-power' });
    if (!gl) return;
    const sh = (type, src) => {
      const s = gl.createShader(type);
      gl.shaderSource(s, src);
      gl.compileShader(s);
      return s;
    };
    const prog = gl.createProgram();
    gl.attachShader(prog, sh(gl.VERTEX_SHADER, 'attribute vec2 p; void main(){ gl_Position = vec4(p,0.,1.); }'));
    gl.attachShader(prog, sh(gl.FRAGMENT_SHADER, frag));
    gl.linkProgram(prog);
    gl.useProgram(prog);
    const buf = gl.createBuffer();
    gl.bindBuffer(gl.ARRAY_BUFFER, buf);
    gl.bufferData(gl.ARRAY_BUFFER, new Float32Array([-1, -1, 3, -1, -1, 3]), gl.STATIC_DRAW);
    const loc = gl.getAttribLocation(prog, 'p');
    gl.enableVertexAttribArray(loc);
    gl.vertexAttribPointer(loc, 2, gl.FLOAT, false, 0, 0);
    const uR = gl.getUniformLocation(prog, 'r');
    const uT = gl.getUniformLocation(prog, 't');
    const uH = gl.getUniformLocation(prog, 'h');

    const reduce = matchMedia('(prefers-reduced-motion: reduce)').matches;
    const scale = 0.5; // render at half resolution — it's a soft background
    const resize = () => {
      canvas.width = Math.max(1, Math.floor(innerWidth * scale));
      canvas.height = Math.max(1, Math.floor(innerHeight * scale));
      gl.viewport(0, 0, canvas.width, canvas.height);
    };
    resize();
    addEventListener('resize', resize);

    let raf, last = 0;
    const start = performance.now();
    const frame = (now) => {
      raf = requestAnimationFrame(frame);
      if (document.hidden || now - last < 33) return; // ~30fps cap
      last = now;
      current += (hue - current) * 0.04; // ease hue changes
      gl.uniform2f(uR, canvas.width, canvas.height);
      gl.uniform1f(uT, reduce ? 20 : (now - start) / 1000);
      gl.uniform1f(uH, current);
      gl.drawArrays(gl.TRIANGLES, 0, 3);
    };
    raf = requestAnimationFrame(frame);
    return () => {
      cancelAnimationFrame(raf);
      removeEventListener('resize', resize);
    };
  });
</script>

<canvas bind:this={canvas} class="fixed inset-0 -z-10 h-full w-full" aria-hidden="true"></canvas>
<div class="pointer-events-none fixed inset-0 -z-10 bg-[radial-gradient(ellipse_at_top,transparent_0%,rgb(7_6_13/0.6)_70%)]"></div>
