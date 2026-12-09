import sys, numpy as np
from PIL import Image
from scipy import ndimage as ndi
s = np.asarray(Image.open(sys.argv[1])) > 127
H, W = s.shape
cx = 956.0
# The canopy's flanks, rows 225..330, as lines: x = a + b*y.
ys = np.arange(225, 331)
left, right = [], []
for y in ys:
    row = np.nonzero(s[y, 700:1212])[0]
    left.append(700 + row.min()); right.append(700 + row.max())
bl = np.polyfit(ys, left, 1); br = np.polyfit(ys, right, 1)
# Where they meet: the apex.
ya = (br[1] - bl[1]) / (bl[0] - br[0])
print("apex y", ya, "x", np.polyval(bl, ya))
s[:225, :] = False
for y in range(int(np.ceil(ya)), 225):
    xl, xr = np.polyval(bl, y), np.polyval(br, y)
    if xl < xr:
        s[y, int(np.floor(xl)):int(np.ceil(xr)) + 1] = True
# A flat underside between the nacelles.
s[640:, 480:1432] = False
f = ndi.gaussian_filter(s.astype(float), 2.5)
s = f > 0.5
ys2, xs2 = np.nonzero(s); print("box", xs2.min(), ys2.min(), xs2.max(), ys2.max())
Image.fromarray((s*255).astype(np.uint8)).save(sys.argv[2])
