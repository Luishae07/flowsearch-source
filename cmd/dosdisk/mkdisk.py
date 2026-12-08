"""mkdisk.py <built v4.0/src folder> <LICENSE> <out.img>: a 1.44 MB boot floppy with MS-DOS 4 as built from
github.com/microsoft/MS-DOS (MIT). IO.SYS and MSDOS.SYS must be the first two files, in one piece at the start."""
import struct
import sys

src, licence, out = sys.argv[1:4]
read = lambda p: open(p, "rb").read()
AUTOEXEC = ("@echo off\r\ncls\r\necho.\r\necho   This is MS-DOS 4\r\necho   built from Microsoft's open source code\r\n"
            "echo.\r\necho   Try:  dir   ver   type license.txt\r\necho.\r\nprompt $p$g\r\n").encode()
files = [("IO      SYS", 0x07, read(src + "/BIOS/IO.SYS")), ("MSDOS   SYS", 0x07, read(src + "/DOS/MSDOS.SYS")),
         ("COMMAND COM", 0x20, read(src + "/CMD/COMMAND/COMMAND.COM")), ("AUTOEXECBAT", 0x20, AUTOEXEC),
         ("LICENSE TXT", 0x20, read(licence).replace(b"\r\n", b"\n").replace(b"\n", b"\r\n"))]

boot = bytearray(read(src + "/BOOT/MSBOOT.BIN")[0x7C00:0x7E00])  # the program is made to sit at 7C00
boot[3:11] = b"MSDOS4.0"
# the disk's measurements: 512 bytes a sector, 1 a cluster, 1 reserved, 2 tables of 9 sectors, 224 entries, 18 x 2
boot[11:62] = struct.pack("<HBHBHHBHHHIIBBBI11s8s", 512, 1, 1, 2, 224, 2880, 0xF0, 9, 18, 2, 0, 0, 0, 0, 0x29, 0x19880000, b"MSDOS4     ", b"FAT12   ")
boot[510:512] = b"\x55\xaa"

disk = bytearray(2880 * 512)
disk[:512] = boot
fat = [0xFF0, 0xFFF]
root = bytearray()
data = 33 * 512  # 1 boot + 2 x 9 table + 14 root sectors
for name, attr, body in files:
    first, count = len(fat), (len(body) + 511) // 512
    fat += [first + i + 1 for i in range(count - 1)] + [0xFFF]
    disk[data + (first - 2) * 512:data + (first - 2) * 512 + len(body)] = body
    root += struct.pack("<11sB10xHHHI", name.encode(), attr, 0, (8 << 9) | (12 << 5) | 7, first, len(body))
packed = bytearray(9 * 512)
for i, v in enumerate(fat):
    at = i * 3 // 2
    if i % 2:
        packed[at] |= (v << 4) & 0xF0
        packed[at + 1] = v >> 4
    else:
        packed[at] = v & 0xFF
        packed[at + 1] |= v >> 8
disk[512:512 + len(packed)] = packed
disk[10 * 512:10 * 512 + len(packed)] = packed
disk[19 * 512:19 * 512 + len(root)] = root
open(out, "wb").write(disk)
print("disk written:", ", ".join("%s %d" % (n.strip(), len(b)) for n, _, b in files))
