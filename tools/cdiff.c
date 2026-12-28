// Drives the ORIGINAL C code of OpenTrail with random keys and prints a digest of
// every screen, for internal/trail/diff_test.go to compare the Go port with.
//   S=opentrail/src; export OT_ASSETS=opentrail/assets (absolute)
//   gcc -O2 -w -std=gnu99 -I$S/engine -I$S/machine -I$S/legacy tools/cdiff.c $S/engine/*.c \\
//     $S/machine/mach.c $S/machine/tune.c $S/legacy/{text,gfx,dalles,floatdraw,hunt,common,menu,buy,trailscr,endscr,screens}.c -lm -o cdiff
//   OREGON_CDIFF=$PWD/cdiff go test ./internal/trail
#include "screen.h"
#include <setjmp.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
static Mach M; static Game g; static Persist p; static Shell sh; static jmp_buf end;
static long frame, maxf; static int wait_, god; static unsigned seed; static const char *pool; static const char*pre; static uint64_t hh=1469598103934665603ull;
void persist_save(const Persist *q,int w){(void)q;(void)w;}
static int load(void*c,const char*name,uint8_t*buf,int max){(void)c;char path[300];snprintf(path,300,"%s/%s.bin",getenv("OT_ASSETS"),name);FILE*f=fopen(path,"rb");if(!f)return -1;int n=fread(buf,1,max,f);fclose(f);return n;}
static void idle(void*c){(void)c;frame++;
 if(frame%5==0){const uint64_t*q=(const uint64_t*)(M.ram+(M.page2?0x4000:0x2000));for(int i=0;i<1024;i++)hh=(hh^q[i])*1099511628211ull;}
 if(frame%20000==0)printf("%ld %016llx %llu lm%d d%d.%d np%d food%g my%ld\n",frame,(unsigned long long)hh,M.cycles,g.lm,g.am,g.ad,g.np,g.pf,g.my_cents);
 if(frame>=maxf)longjmp(end,1);
 if(wait_>0){wait_--;return;} if(frame<300)return;
 if((M.kbd&0x80)||M.kq_head!=M.kq_tail)return;
 int k; if(*pre)k=*pre++; else {seed=seed*1103515245u+12345u;k=pool[(seed>>16)%strlen(pool)];}
 mach_key_push(&M,(uint8_t)(k=='~'?13:k=='^'?27:k=='<'?8:k=='>'?21:k=='@'?1:k)); wait_=3;}
static void obs(void*c,const Game*G,const Req*r,int ans,int v){(void)c;(void)r;(void)v;if(!god||ans)return;Game*x=(Game*)G;if(x->lm==0&&x->m==0)return;x->h=20;x->pf=x->inv[8]=900;x->inv[2]=8;x->inv[3]=9;x->inv[4]=300;x->inv[5]=x->inv[6]=x->inv[7]=2;if(x->my_cents<50000)x->my_cents=50000;}
int main(int c,char**v){(void)c;seed=atoi(v[1]);maxf=atol(v[2]);pool=v[3];pre=v[4];god=atoi(v[5]);
 persist_default(&p);sh_power_on(&M);M.idle=idle;M.load=load;M.cycles=M.frame_at=seed*1000003ull;sh.m=&M;sh.g=&g;sh.persist=&p;ot_set_observer(obs,0);
 if(!setjmp(end))menu_program(&sh);
 printf("end %ld %016llx %llu clicks %lu\n",frame,(unsigned long long)hh,M.cycles,M.clicks);uint64_t t=1469598103934665603ull;for(unsigned i=0;i<sizeof p;i++)t=(t^((uint8_t*)&p)[i])*1099511628211ull;printf("persist %016llx\n",(unsigned long long)t);return 0;}
