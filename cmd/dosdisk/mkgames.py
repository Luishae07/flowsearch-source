"""mkgames.py <FastDoom zip> <Freedoom zip> <msdos4.img> <games.img>: the hard disk C: with Doom for the MS-DOS box on
the home page (FastDoom, GPL; Freedoom levels, BSD) and the DOOM command on the boot floppy. Run as root (loop mounts)."""
import os
import struct
import subprocess
import sys
import tempfile
import zipfile

fast, free, floppy, out = sys.argv[1:5]
HEADS, SECTORS, CYLINDERS = 16, 63, 81  # the shape the emulator's disk has
total = HEADS * SECTORS * CYLINDERS


def chs(lba):
    c, rest = divmod(lba, HEADS * SECTORS)
    h, s = divmod(rest, SECTORS)
    return bytes((h, (s + 1) | ((c >> 2) & 0xC0), c & 0xFF))


with open(out, "wb") as f:  # a partition table with one DOS partition, then room for it
    mbr = bytearray(512)
    mbr[446:462] = b"\x80" + chs(63) + b"\x06" + chs(total - 1) + struct.pack("<II", 63, total - 63)
    mbr[510:] = b"\x55\xaa"
    f.write(mbr)
    f.truncate(total * 512)


def mounted(image, options, work):
    folder = tempfile.mkdtemp(dir=os.path.dirname(os.path.abspath(out)))
    subprocess.run(["mount", "-o", options, image, folder], check=True)
    try:
        work(folder)
    finally:
        subprocess.run(["umount", folder], check=True)
        os.rmdir(folder)


part = out + ".part"
subprocess.run(["/usr/sbin/mkfs.vfat", "-C", "-F", "16", "-s", "4", "-a", "-R", "1", "-r", "512", "-h", "63", "-g", "%d/%d" % (HEADS, SECTORS), "-n", "GAMES", part,
                str((total - 63) // 2)], check=True, capture_output=True)


def fill(c):
    os.mkdir(c + "/DOOM")
    z, w = zipfile.ZipFile(fast), zipfile.ZipFile(free)
    for name in z.namelist():  # FastDoom's tables, fonts and data: it hangs without them
        if not name.endswith("/") and not name.upper().endswith((".EXE", ".SBK", ".MID")):
            os.makedirs(os.path.dirname(c + "/DOOM/" + name.upper()), exist_ok=True)
            open(c + "/DOOM/" + name.upper(), "wb").write(z.read(name))
    # freedoom1 has four episodes, like The Ultimate Doom: FastDoom knows that by the name doomu.wad
    files = {"DOOM/DOOM.EXE": z.read("FDOOM13H.EXE"), "DOOM/DOOMU.WAD": w.read("freedoom-0.13.0/freedoom1.wad"),
             "DOOM/COPYING.TXT": w.read("freedoom-0.13.0/COPYING.txt")}
    for name, body in files.items():
        open(c + "/" + name, "wb").write(body)


mounted(part, "loop", fill)
with open(out, "r+b") as f, open(part, "rb") as p:
    f.seek(63 * 512)
    f.write(p.read())
    f.seek(63 * 512 + 3)
    f.write(b"MSDOS4.0")  # DOS 4 only believes a disk's measurements if it knows the name of who formatted it
os.remove(part)


def command(a):
    open(a + "/DOOM.BAT", "wb").write(b"@echo off\r\necho.\r\necho   When Doom asks (Y/N), press Y\r\necho.\r\nC:\r\ncd \\DOOM\r\nDOOM.EXE -nosound\r\nA:\r\n")
    auto = open(a + "/AUTOEXEC.BAT", "rb").read().replace(b"dir   ver   type license.txt", b"doom   dir   ver")
    if len(sys.argv) > 5:  # a fifth argument: the built v4.0/src/CMD folder, whose programs go into A:\DOS
        os.makedirs(a + "/DOS", exist_ok=True)
        for folder, _, names in os.walk(sys.argv[5]):
            for n in names:
                if n.upper().endswith((".COM", ".EXE")) and n.upper() != "COMMAND.COM":
                    open(a + "/DOS/" + n.upper(), "wb").write(open(os.path.join(folder, n), "rb").read())
        auto = auto.replace(b"doom   dir   ver", b"doom   mem   tree   dir")
        if b"path " not in auto:
            auto += b"path A:\\;A:\\DOS\r\n"
    open(a + "/AUTOEXEC.BAT", "wb").write(auto)


mounted(floppy, "loop", command)
print("games disk:", os.path.getsize(out), "bytes")
