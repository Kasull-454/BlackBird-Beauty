import sys, numpy as np
from PIL import Image
from scipy import ndimage as ndi
src, out = sys.argv[1], sys.argv[2]
L = np.asarray(Image.open(src).convert("L")).astype(float)
L = ndi.gaussian_filter(L, 1.5)
floor = 785
m = L > 3.0
m[floor:, :] = False
m = ndi.binary_closing(m, structure=np.ones((15, 15)), iterations=2)
m = ndi.binary_fill_holes(m)
lab, n = ndi.label(m)
sizes = ndi.sum(m, lab, range(1, n+1))
keep = lab == (1 + int(np.argmax(sizes)))
keep = ndi.binary_opening(keep, structure=np.ones((7, 7)))
Image.fromarray((keep*255).astype(np.uint8)).save(out)
ys, xs = np.nonzero(keep); print("box", xs.min(), ys.min(), xs.max(), ys.max())
