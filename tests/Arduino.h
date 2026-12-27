#pragma once
#include <cstdint>
#include <cstdio>
#include <cstdarg>
#include <string>
#include <deque>
#define LOW 0
#define HIGH 1
#define INPUT 0
#define OUTPUT 1
#define INPUT_PULLUP 2
extern uint32_t fakeTime;
extern bool physical[6];
extern int modes[40];
inline uint32_t millis(){return fakeTime;}
inline void delay(unsigned long ms){fakeTime+=ms;}
inline void delayMicroseconds(unsigned long){}
inline void digitalWrite(int,int){}
inline void pinMode(int p,int m){modes[p]=m;}
inline int digitalRead(int p){const int c[]={0,1,2}; int r=p==5?0:1; for(int i=0;i<3;i++) if(modes[c[i]]==OUTPUT && physical[r*3+i])return LOW;return HIGH;}
struct FakeSerial {
 std::deque<char> q;std::string out;
 void begin(int){}
 int available(){return q.size();}
 int read(){char c=q.front();q.pop_front();return c;}
 void printf(const char* fmt,...){char b[256];va_list a;va_start(a,fmt);vsnprintf(b,sizeof(b),fmt,a);va_end(a);out+=b;}
 void input(std::string s){for(char c:s)q.push_back(c);}
};
extern FakeSerial Serial;
