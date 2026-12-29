       IDENTIFICATION DIVISION.
       PROGRAM-ID. C05THRU.
       DATA DIVISION.
       WORKING-STORAGE SECTION.
       01 I PIC 9 VALUE 0.
       PROCEDURE DIVISION.
       MAIN-P.
           PERFORM P-ONE THRU P-EXIT UNTIL I = 3.
           DISPLAY I.
           STOP RUN.
       P-ONE.
           ADD 1 TO I.
       P-EXIT.
           EXIT.
