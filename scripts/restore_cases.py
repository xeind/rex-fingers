"""Writes seeded random screens for scripts/test_restore_property.sh.

  python3 -I scripts/restore_cases.py SEED COUNT DIR

Each case is DIR/N.txt, the bytes a program prints, and DIR/N.cols, the
pane width it is printed at. The lines are made to wrap: lengths near one,
two, and three times the width, a URL in every case so there is a hint,
color that runs across a wrap, and wide characters that may land on the
last column.
"""
import os
import random
import sys

seed, count, out = int(sys.argv[1]), int(sys.argv[2]), sys.argv[3]
rng = random.Random(seed)
os.makedirs(out, exist_ok=True)
words = ["build", "path", "/usr/local/bin", "ok", "/tmp/a", "deadbeef01", "status", "log"]
wide = ["日本", "語", "データ", "設定", "ファイル", "中文", "한국어"]
colors = ["\033[31m", "\033[1;32m", "\033[35m", "\033[4m", "\033[38;5;208m"]


def cells(s):
    return sum(2 if ord(ch) > 0x2E7F else 1 for ch in s)


def line(cols):
    target = rng.choice([cols - 1, cols, cols + 1, 2 * cols - 1, 2 * cols, 2 * cols + 3, 3 * cols - 2, rng.randint(5, 3 * cols)])
    parts, used = [], 0
    if rng.random() < 0.5:
        u = "https://example.com/" + "x" * rng.randint(5, cols)
        parts.append(u)
        used += len(u)
    while used < target:
        if rng.random() < 0.3:
            w = rng.choice(wide)
        else:
            w = rng.choice(words)
        if used + cells(w) + 1 > target and used > 0:
            pad = target - used
            w = "-" * max(pad, 0)
            if not w:
                break
        parts.append(w)
        used += cells(w) + 1
    text = " ".join(parts)
    if rng.random() < 0.4 and len(text) > 10:
        i = rng.randint(0, len(text) // 2)
        j = rng.randint(i + 1, len(text))
        text = text[:i] + rng.choice(colors) + text[i:j] + "\033[0m" + text[j:]
    return text


for n in range(count):
    cols = rng.choice([40, 57, 70, 83])
    lines = [line(cols) for _ in range(rng.randint(2, 5))]
    lines.append("hint me https://example.com/%d" % n)
    with open(os.path.join(out, "%d.txt" % n), "w") as f:
        f.write("\n".join(lines) + "\n")
    with open(os.path.join(out, "%d.cols" % n), "w") as f:
        f.write(str(cols))
