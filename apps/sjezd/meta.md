---
slug: sjezd
name: Sjezd
repo: lioilsources/Sjezd
tagline: Zimní sjezd z pohledu jezdce — lyže, boby, skeleton a saně, řízené náklonem telefonu
featured: false
langs: cs,en
desktop:
mobile: web
artifacts: none
icon_src: public/icon.svg
appstore:
playstore:
testflight:
play: https://lioilsources.github.io/Sjezd/
---
Sjezd je zimní hra z pohledu jezdce. Řítíš se dolů po trati a jde jen o čas:
**sjezd na lyžích, boby, skeleton a saně**. Každá disciplína se řídí jinak.
Lyžař jede mezi branami, skáče a v oblouku se zakusuje do svahu. Boby, skeleton
a saně letí ledovým korytem a v zatáčkách vyjíždějí po klopené stěně.

### Ovládání

Na telefonu se řídí náklonem. Náklon do stran zatáčí, náklon horního okraje
od sebe nebo k sobě mění polohu: vajíčko, aero, brzda. Kdo nechce naklánět, přepne
v nastavení na dotykovou páčku. Na počítači stačí šipky a mezerník.
Hraje se na výšku i na šířku, jak držíš telefon.

Start se ťuká: po odpočtu odpich holemi, u bobů rozběh střídáním levé a pravé
poloviny obrazovky a naskočení. Dobrý start ušetří desetiny.

### Dva režimy

- **Asistovaný** pomáhá s řízením, minutá brána stojí 1,5 s. Dojedeš i bez
  řízení.
- **Manuální** je celé na tobě a minutá brána znamená diskvalifikaci.

Po dojezdu ukáže mezičasy, nejvyšší rychlost a přetížení. Osobní rekordy se
ukládají v prohlížeči pro každou disciplínu a režim zvlášť.

### Fyzika

Jízdu počítá vlastní deterministická simulace s krokem 1/240 s: gravitace,
odpor vzduchu, tření, odstředivá síla v klopené zatáčce, skoky. Výsledky drží
automatické testy proti nezávislé referenční simulaci v Pythonu, takže stejná
jízda dá vždy stejný čas na tisícinu.

### Stav

Hratelné jsou všechny čtyři disciplíny se starty, branami, výsledky a rekordy.
Grafika je zatím šedý prototyp. Na řadě je kamera naplno, sníh, částice
a zvuk, pak ladění pocitu z jízdy. Hraje se rovnou v prohlížeči, nic se
neinstaluje.
