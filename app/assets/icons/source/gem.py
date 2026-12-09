import sys, re, numpy as np
from PIL import Image
from scipy import ndimage as ndi
from skimage import measure
mask_path, tdir, out = sys.argv[1], sys.argv[2], sys.argv[3]
s = np.asarray(Image.open(mask_path)) > 127
# A blunter tip, and no specks under the wing.
s[:150, :] = False
s = ndi.binary_opening(s, structure=np.ones((5, 5)))
lab, n = ndi.label(s)
sizes = ndi.sum(s, lab, range(1, n+1))
s = lab == (1 + int(np.argmax(sizes)))
# The gear's stubs under the fuselage: narrow, so a horizontal opening in
# that band takes them away and keeps the wide underside.
band = s[580:, 470:1442]
band = ndi.binary_closing(band, structure=np.ones((1, 81)))
s[580:, 470:1442] = ndi.binary_opening(band, structure=np.ones((1, 181)))
s = ndi.gaussian_filter(s.astype(float), 2.0) > 0.5
ys, xs = np.nonzero(s)
x0, x1, y0, y1 = xs.min(), xs.max() + 1, ys.min(), ys.max() + 1
side = 684.0
k = side / max(x1 - x0, y1 - y0)
cx, cy = (x0 + x1) / 2, (y0 + y1) / 2
pad = np.pad(s, 2).astype(float)
parts = []
for c in measure.find_contours(pad, 0.5):
    c = measure.approximate_polygon(c, 0.7)
    if len(c) < 4:
        continue
    pts = [(512 + (x - 2 - cx) * k, 512 + (y - 2 - cy) * k) for y, x in c]
    parts.append("M" + " L".join(f"{x:.1f} {y:.1f}" for x, y in pts) + "Z")
path = f'<path fill-rule="evenodd" d="{" ".join(parts)}"/>'
print("symbol", round((x1 - x0) * k), "x", round((y1 - y0) * k), "contours", len(parts))
for name, tpl in (("dark", "template.svg"), ("light", "template-radiant.svg")):
    svg = open(f"{tdir}/{tpl}").read()
    svg = re.sub(r"<title>.*?</title>", "<title>BlackBird Beauty</title>", svg, flags=re.S)
    svg = re.sub(r'(<g id="glyph">)(.*?)(</g>)', lambda m: m.group(1) + "\n      " + path + "\n    " + m.group(3), svg, count=1, flags=re.S)
    open(f"{out}/icon-{name}.svg", "w").write(svg)
