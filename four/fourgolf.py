import sys
R=range
N=len
def P(p,l,z):
 for i in R(z,N(l)+1,z):
  m=l[i:i+z]
  for j in R(N(m)):
   if p[j]=='?':p[j]=m[j]
   if m[j] not in [p[j],'?']:return 0
 return 1
def G(l):
 for z in R(1,N(l)+1):
  if P(l[:z],l,z):return z
 return 0
with open(sys.argv[1], "r") as f:L=f.read()
t=0
for l in L.split():t+=G(list(l))
print(t,G(list(L.replace('\n', ''))))