10 ' N88-BASIC GRAPHICS DEMO
20 screen 3:console 0,25,0:width 80:cls 3
30 locate 28,0:color 6:print "*** N88-BASIC GRAPHICS ***":color 7
40 for i=0 to 639 step 16
50 line(0,32)-(i,200),(i\16) mod 7+1
60 line(639,32)-(639-i,200),(i\16) mod 7+1
70 next
80 for r=10 to 74 step 8:circle(320,276),r,(r\8) mod 7+1:next
90 circle(110,276),70,2,,,,f,2
100 circle(110,276),45,6,,,,f,6
110 line(460,216)-(600,336),4,bf
120 line(480,236)-(580,316),7,b
130 paint(530,276),5,7
140 circle(320,276),82,7,-0.5,-2.6,.8
150 dim a%(100):circle(16,376),12,6,,,,f,6
160 get@(0,362)-(32,390),a%
170 line(0,362)-(32,390),0,bf
180 for x=0 to 600 step 8
190 put@(x,362),a%,pset:sleep .02:if x<600 then put@(x,362),a%,xor
200 next
210 play "t180 l8 o4 cdefgab>c"
220 locate 0,24:print "HIT ANY KEY";
230 if inkey$="" then 230
240 cls 3:console 0,24,1:locate 0,0
