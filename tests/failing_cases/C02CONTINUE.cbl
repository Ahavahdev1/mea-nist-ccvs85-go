       IDENTIFICATION DIVISION.
       PROGRAM-ID. C02CONTINUE.
       DATA DIVISION.
       WORKING-STORAGE SECTION.
       01 RC PIC XX VALUE '00'.
       01 E PIC X VALUE 'N'.
       PROCEDURE DIVISION.
       MAIN-P.
           EVALUATE RC
             WHEN '00'
               CONTINUE
             WHEN '10'
               MOVE 'Y' TO E
           END-EVALUATE.
           DISPLAY E.
           STOP RUN.
