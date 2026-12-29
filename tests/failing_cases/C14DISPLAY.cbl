       IDENTIFICATION DIVISION.
       PROGRAM-ID. C14DISPLAY.
       DATA DIVISION.
       WORKING-STORAGE SECTION.
       01 ID-N PIC 9(5) VALUE 42.
       01 PRICE PIC 9(5)V99 VALUE 19.40.
       01 AMT  PIC S9(5)V99 VALUE -19.40.
       01 TOT  PIC +ZZ,ZZZ.ZZ.
       01 G.
          05 K PIC 9(3) VALUE 7.
          05 T PIC X(2) VALUE 'AB'.
       PROCEDURE DIVISION.
       MAIN-P.
           DISPLAY ID-N.
           DISPLAY PRICE.
           MOVE AMT TO TOT.
           DISPLAY '[' TOT ']'.
           DISPLAY G.
           STOP RUN.
