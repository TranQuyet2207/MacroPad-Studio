// A complete, deterministic MPS2 recording produced by the real .ino.
#include "Arduino.h"
#include <iostream>
uint32_t fakeTime=0;bool physical[6]={};int modes[40]={};FakeSerial Serial;
#include "../firmware/MacroPad_USB/MacroPad_USB.ino"
void advance(unsigned ms){for(unsigned i=0;i<ms;i+=2)loop();}
int main(){
 setup();
 Serial.input("HELLO 0123456789abcdef0123456789abcdef\n");
 advance(50);
 physical[0]=true;physical[2]=true;advance(80);
 physical[2]=false;advance(940);
 Serial.input("HELLO 0123456789abcdef0123456789abcdef\n");
 advance(1050);physical[0]=false;advance(50);
 std::cout<<Serial.out;
}
