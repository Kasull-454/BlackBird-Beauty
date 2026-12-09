import sys, numpy as np
from PIL import Image
from scipy import ndimage as ndi
m = np.asarray(Image.open(sys.argv[1])) > 127
H, W = m.shape
cx = 956.0
xs = np.arange(W)
mx = np.round(2*cx - xs).astype(int)
ok = (mx >= 0) & (mx < W)
mir = np.zeros_like(m); mir[:, xs[ok]] = m[:, mx[ok]]
s = m | mir
# Near the nose, only what both halves see: the glare is on one side.
s[:240, :] = (m & mir)[:240, :]
s[:150, :] = False
s[660:, :] = False
# The thin bits at the wing tips: an opening as wide as them, out there.
tips = ndi.binary_opening(s, structure=np.ones((15, 15)))
s[:, :310] = tips[:, :310]
s[:, W-(W-int(2*cx-310)):] = tips[:, int(2*cx-310):]
s = ndi.binary_opening(s, structure=np.ones((7, 7)))
lab, n = ndi.label(s)
sizes = ndi.sum(s, lab, range(1, n+1))
s = lab == (1 + int(np.argmax(sizes)))
holes = ndi.binary_fill_holes(s) & ~s
hl, hn = ndi.label(holes)
for i in range(1, hn+1):
    if (hl == i).sum() < 1500:
        s[hl == i] = True
# Smooth edges.
f = ndi.gaussian_filter(s.astype(float), 3.0)
s = f > 0.5
ys, xs2 = np.nonzero(s); print("box", xs2.min(), ys.min(), xs2.max(), ys.max())
Image.fromarray((s*255).astype(np.uint8)).save(sys.argv[2])
