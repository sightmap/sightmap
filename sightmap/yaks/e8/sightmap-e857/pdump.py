import socket, sys, json
sock=sys.argv[1]
s=socket.socket(socket.AF_UNIX); s.settimeout(90); s.connect(sock)
s.sendall(b'{"id":1,"cmd":"dump","args":{"swiftui":true,"onScreen":true}}\n')
buf=b''; last=None
try:
    while True:
        c=s.recv(1<<20)
        if not c: print("CRASH (app died); last host:", (last or "?")[:70]); break
        buf+=c
        while b'\n' in buf:
            line,buf=buf.split(b'\n',1)
            if line.startswith(b'{"recovered"'): print("recovered from trap in", json.loads(line)["recovered"]["cls"][:50]); continue
            if line.startswith(b'{"progress"'):
                last=json.loads(line)["progress"]["cls"]; continue
            r=json.loads(line); hs=r["result"]["hosts"]
            print("ok   hosts=%d bytes=%d"%(len(hs), sum(h["info"]["bytes"] for h in hs)))
            sys.exit(0)
except socket.timeout:
    print("TIMEOUT; last:", last)
