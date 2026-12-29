       IDENTIFICATION DIVISION.
       PROGRAM-ID. C11COND88.
       DATA DIVISION.
       WORKING-STORAGE SECTION.
       01 FB.
          05 TOKEN.
             88 FB-OK   VALUE X'00000000'.
             88 FB-BAD  VALUE X'000309CC'.
             10 SEV PIC S9(4) BINARY.
             10 MSG PIC S9(4) BINARY.
       PROCEDURE DIVISION.
       MAIN-P.
           MOVE 3 TO SEV.
           MOVE 2508 TO MSG.
           EVALUATE TRUE
             WHEN FB-OK  DISPLAY 'Date is valid'
             WHEN FB-BAD DISPLAY 'Datevalue error'
             WHEN OTHER  DISPLAY 'Date is invalid'
           END-EVALUATE.
           STOP RUN.
