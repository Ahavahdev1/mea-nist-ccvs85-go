       IDENTIFICATION DIVISION.
       PROGRAM-ID. C03SENTENCE.
       DATA DIVISION.
       WORKING-STORAGE SECTION.
       01 I PIC 9 VALUE 0.
       01 D PIC 9 VALUE 0.
       PROCEDURE DIVISION.
       MAIN-P.
           PERFORM UNTIL I = 3
             ADD 1 TO I
             IF I = 1
               CONTINUE
             ELSE
               NEXT SENTENCE
             END-IF
             ADD 1 TO D
           END-PERFORM.
           DISPLAY I ' ' D.
           STOP RUN.
