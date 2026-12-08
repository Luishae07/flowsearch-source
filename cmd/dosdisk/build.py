"""build.py <unpacked v4.0 folder>: builds MS-DOS 4 from github.com/microsoft/MS-DOS with DOSBox.
The upload has Unix line endings and some garbled characters, and its C headers are in TOOLS\\BLD, not where SETENV says."""
import os
import re
import subprocess
import sys

root = os.path.abspath(sys.argv[1])
for folder, _, files in os.walk(root + "/src"):
    for name in files:
        path = os.path.join(folder, name)
        body = open(path, "rb").read()
        if b"\0" in body or name.lower().endswith((".exe", ".com", ".lib", ".obj", ".sys")):
            continue
        body = re.sub(rb"(?:\xef\xbf\xbd|[\xc2-\xdf][\x80-\xbf]|[\xe0-\xef][\x80-\xbf]{2})", b"#", body)
        open(path, "wb").write(body.replace(b"\r\n", b"\n").replace(b"\n", b"\r\n"))

work = os.path.dirname(root)
conf = os.path.join(work, "dosbox.conf")
open(conf, "w").write("[cpu]\ncore=dynamic\ncycles=max\n[mixer]\nnosound=true\n[speaker]\npcspeaker=false\n")
commands = ["mount d " + root, "d:", r"call d:\src\setenv.bat", r"set INCLUDE=d:\src\tools\bld\inc", r"set LIB=d:\src\tools\bld\lib",
            r"cd \src", r"nmake > d:\build.log", "exit"]
env = dict(os.environ, HOME=work, SDL_VIDEODRIVER="dummy", SDL_AUDIODRIVER="dummy")
subprocess.run(["dosbox", "-conf", conf] + [a for c in commands for a in ("-c", c)], env=env, capture_output=True, timeout=560)
