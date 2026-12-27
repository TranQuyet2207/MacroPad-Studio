// MacroPad Studio 2.0 | ESP32-C3 USB CDC
#include <Arduino.h>
#include <string.h>
const uint8_t ROWS[] = {5,6};
const uint8_t COLS[] = {0,1,2};
const uint32_t DEBOUNCE_MS = 25, HOLD_MS = 2000, SESSION_MS = 3500;
struct Key { bool raw=false, stable=false, armed=false, fired=false; uint32_t changed=0, down=0, pulse=0; };
Key keys[6];
char session[33] = {}, line[80] = {};
size_t used=0;
bool overflow=false;
uint32_t lastHello=0;
bool active=false;
uint32_t sequenceNo=0;

bool validToken(const char* s) {
  if (strlen(s)!=32) return false;
  for (int i=0;i<32;i++) if (!((s[i]>='0'&&s[i]<='9')||(s[i]>='a'&&s[i]<='f'))) return false;
  return true;
}
void disarm() {
  for (auto &k:keys) { k.armed=false; k.fired=true; }
}
void serviceSerial(uint32_t now) {
  if (active && now-lastHello>=SESSION_MS) { active=false; disarm(); }
  // Bound serial work so a noisy host cannot starve scanning.
  for (int budget=0; budget<128 && Serial.available(); ++budget) {
    char c=(char)Serial.read();
    if (c=='\n') {
      line[used]=0;
      if (!overflow && strncmp(line,"HELLO ",6)==0 && validToken(line+6)) {
        if (!active || strcmp(session,line+6)!=0) { disarm(); sequenceNo=0; strcpy(session,line+6); }
        active=true; lastHello=now;
        Serial.printf("MPS2 READY %s 2.0 %lu\n",session,(unsigned long)sequenceNo);
      }
      used=0; overflow=false;
    } else if (c!='\r' && !overflow) {
      if (used<sizeof(line)-1) line[used++]=c;
      else overflow=true;
    }
  }
}
// Duration and sequence are unsigned even across millis() rollover.
void emitKey(int index, const char* kind, uint32_t elapsed) {
  Serial.printf("KEY %s %lu %d %s %lu\n",session,(unsigned long)++sequenceNo,
                index+1,kind,(unsigned long)elapsed);
}
void setup() {
  Serial.begin(115200);
  for (auto p:ROWS) pinMode(p,INPUT_PULLUP);
  for (auto p:COLS) pinMode(p,INPUT);
}
void loop() {
  uint32_t now=millis();
  serviceSerial(now);
  bool sample[6]={};
  for (int c=0;c<3;c++) {
    digitalWrite(COLS[c],LOW);
    pinMode(COLS[c],OUTPUT);
    delayMicroseconds(100);
    for (int r=0;r<2;r++) sample[r*3+c]=(digitalRead(ROWS[r])==LOW);
    pinMode(COLS[c],INPUT);
  }
  now=millis();
  for (int i=0;i<6;i++) {
    Key &k=keys[i];
    if (sample[i]!=k.raw) { k.raw=sample[i]; k.changed=now; }
    if (k.raw!=k.stable && now-k.changed>=DEBOUNCE_MS) {
      k.stable=k.raw;
      if (k.stable) {
        k.down=k.pulse=now; k.fired=false;
        if (active && k.armed) emitKey(i,"DOWN",0);
      } else if (active && k.armed) {
        emitKey(i,"UP",k.changed-k.down);
      }
    }
    if (active && !k.raw && !k.stable && now-k.changed>=DEBOUNCE_MS) k.armed=true;
    if (!active || !k.armed || !k.raw || !k.stable) continue;
    if (i==0 && !k.fired && now-k.down>=HOLD_MS) {
      k.fired=true;
      emitKey(i,"HOLD",now-k.down);
    } else if (i!=0 && now-k.pulse>=60) {
      // Windows repeats only when it receives fresh physical samples.
      k.pulse=now;
      emitKey(i,"TICK",now-k.down);
    }
  }
  delay(2);
}
