       IDENTIFICATION DIVISION.
       PROGRAM-ID. C04READINTO.
       ENVIRONMENT DIVISION.
       INPUT-OUTPUT SECTION.
       FILE-CONTROL.
           SELECT F ASSIGN TO 'c04.dat' FILE STATUS IS S.
       DATA DIVISION.
       FILE SECTION.
       FD F.
       01 FR PIC X(3).
       WORKING-STORAGE SECTION.
       01 W.
          05 W-ID PIC 9(3) VALUE 0.
       01 S PIC XX.
       PROCEDURE DIVISION.
       MAIN-P.
           OPEN OUTPUT F.
           MOVE '042' TO FR.
           WRITE FR.
           CLOSE F.
           OPEN INPUT F.
           READ F RECORD INTO W
             AT END DISPLAY 'END'
           END-READ.
           DISPLAY W-ID.
           CLOSE F.
           STOP RUN.
