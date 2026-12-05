import sys, struct
d=open(sys.argv[1],'rb').read()
magic,version,typ,lexsize,lsize,rsize,dsize,tsize,fsize,dummy=struct.unpack('<10I',d[:40])
charset=d[40:72].split(b'\0')[0]
print('version',version,'type',typ,'lex',lexsize,'l',lsize,'r',rsize,'charset',charset, file=sys.stderr)
off=72+dsize
toks=d[off:off+tsize]; feats=d[off+tsize:off+tsize+fsize]
for i in range(0,len(toks),16):
    lc,rc,pid,wc,f,comp=struct.unpack('<HHHhII',toks[i:i+16])
    fe=feats[f:feats.index(b'\0',f)].decode('utf-8')
    print(i//16,lc,rc,wc,fe)
