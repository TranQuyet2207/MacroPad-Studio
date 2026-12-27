#include "Arduino.h"
#include <cassert>
#include <iostream>
uint32_t fakeTime=0;bool physical[6]={};int modes[40]={};FakeSerial Serial;
#include "../firmware/MacroPad_USB/MacroPad_USB.ino"
const std::string token="0123456789abcdef0123456789abcdef";
const std::string token2="aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa";
void run(unsigned ms){auto start=fakeTime;while(fakeTime-start<ms)loop();}
void hello(std::string t=token){Serial.input("HELLO "+t+"\n");run(4);assert(Serial.out.find("MPS2 READY "+t)!=std::string::npos);Serial.out.clear();}
int count(std::string s){int n=0;for(size_t i=0;(i=Serial.out.find(s,i))!=std::string::npos;i+=s.size())n++;return n;}
int main(){
 setup();
 assert(ROWS[0]==5 && ROWS[1]==6 && COLS[0]==0 && COLS[1]==1 && COLS[2]==2);
 Serial.input("HELLO bad\n"+std::string(100,'a')+"\n");run(30);assert(!active);
 physical[0]=true;run(100);hello();run(2200);assert(Serial.out.empty());
 physical[0]=false;run(40);hello();
 for(int i=0;i<6;i++){
  physical[i]=true;run(5);physical[i]=false;run(5);assert(Serial.out.empty());
  for(int j=0;j<3;j++){
   physical[i]=true;run(40);physical[i]=false;run(40);
   assert(count(" "+std::to_string(i+1)+" DOWN 0")==1 && count(" UP ")==1 && !count(" HOLD "));
   Serial.out.clear();
  }
 }
 hello();physical[0]=true;run(2026);assert(!count(" HOLD "));run(500);assert(count(" 1 HOLD 2000")==1);
 physical[0]=false;run(40);hello();
 for(auto& b:physical)b=true;
 run(120);assert(count(" DOWN ")==6 && count(" TICK ")==5);
 hello(token2);run(2300);assert(Serial.out.empty());
 run(1300);assert(!active);hello();run(120);assert(Serial.out.empty());
 for(auto& b:physical)b=false;
 run(60);assert(Serial.out.empty());
 fakeTime=UINT32_MAX-60;run(40);hello();
 physical[1]=true;run(160);physical[1]=false;run(40);
 assert(count(" 2 DOWN ")==1 && count(" 2 UP ")==1 && active);
 for(auto p:COLS)assert(modes[p]==INPUT);
 std::cout<<"Firmware simulation OK\n";
}
