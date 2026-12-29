       IDENTIFICATION DIVISION.
       PROGRAM-ID. C08REDEFINES.
       DATA DIVISION.
       WORKING-STORAGE SECTION.
       01 TS PIC X(8) VALUE SPACES.
       01 TS-R REDEFINES TS.
          05 YY PIC 9(4).
          05 MM PIC 9(2).
          05 DD PIC 9(2).
       PROCEDURE DIVISION.
       MAIN-P.
           MOVE 2022 TO YY.
           MOVE 07 TO MM.
           MOVE 18 TO DD.
           DISPLAY '[' TS ']'.
           STOP RUN.
