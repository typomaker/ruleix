TEXT github.com/typomaker/ruleix.(*Index[go.shape.struct { github.com/typomaker/ruleix_test.productionDumpOffer; CustomerUUID github.com/google/uuid.UUID "json:\"customer_uuid\""; Activity github.com/typomaker/ruleix_test.productionDumpRange "json:\"activity\""; SlotTime github.com/typomaker/ruleix_test.productionDumpRange "json:\"slot_time\"" },go.shape.[16]uint8]).searchBatch(SB) /private/tmp/ruleix-public-production/context-prototype/candidate-src/search_batch.go
  search_batch.go:62    0x10021ee40     f9400b90        MOVD 16(R28), R16
  search_batch.go:62    0x10021ee44     d10103f1        SUB $64, RSP, R17
  search_batch.go:62    0x10021ee48     eb10023f        CMP R16, R17
  search_batch.go:62    0x10021ee4c     54001dc9        BLS 238(PC)
  search_batch.go:62    0x10021ee50     f8140ffe        MOVD.W R30, -192(RSP)
  search_batch.go:62    0x10021ee54     f81f83fd        MOVD R29, -8(RSP)
  search_batch.go:62    0x10021ee58     d10023fd        SUB $8, RSP, R29
  search_batch.go:62    0x10021ee5c     f9006fe2        MOVD R2, 216(RSP)
  search_batch.go:62    0x10021ee60     f9007be5        MOVD R5, 240(RSP)
  search_batch.go:62    0x10021ee64     f9005bff        MOVD ZR, 176(RSP)
  search_batch.go:62    0x10021ee68     3901bfff        MOVB ZR, 111(RSP)
  search_batch.go:62    0x10021ee6c     3901b7ff        MOVB ZR, 109(RSP)
  search_batch.go:63    0x10021ee70     eb0300df        CMP R3, R6
  search_batch.go:63    0x10021ee74     54001b21        BNE 217(PC)
  search_batch.go:66    0x10021ee78     b40013e3        CBZ R3, 159(PC)
  search_batch.go:63    0x10021ee7c     f90067e0        MOVD R0, 200(RSP)
  search_batch.go:63    0x10021ee80     f9006be1        MOVD R1, 208(RSP)
  search_batch.go:63    0x10021ee84     390423e8        MOVB R8, 264(RSP)
  search_batch.go:63    0x10021ee88     f9008be9        MOVD R9, 272(RSP)
  search_batch.go:63    0x10021ee8c     f9007be5        MOVD R5, 240(RSP)
  search_batch.go:63    0x10021ee90     f90077e4        MOVD R4, 232(RSP)
  search_batch.go:63    0x10021ee94     f9006fe2        MOVD R2, 216(RSP)
  search_batch.go:63    0x10021ee98     f90073e3        MOVD R3, 224(RSP)
  search_batch.go:63    0x10021ee9c     f90083e7        MOVD R7, 256(RSP)
  search_batch.go:63    0x10021eea0     f9007fe6        MOVD R6, 248(RSP)
  search_batch.go:69    0x10021eea4     f9403421        MOVD 104(R1), R1
  search_batch.go:69    0x10021eea8     aa0303e2        MOVD R3, R2
  search_batch.go:69    0x10021eeac     94001b35        CALL github.com/typomaker/ruleix.(*Index[go.shape.struct { github.com/typomaker/ruleix_test.productionDumpOffer; CustomerUUID github.com/google/uuid.UUID "json:\"customer_uuid\""; Activity github.com/typomaker/ruleix_test.productionDumpRange "json:\"activity\""; SlotTime github.com/typomaker/ruleix_test.productionDumpRange "json:\"slot_time\"" },go.shape.[16]uint8]).batchContext(SB)
  search_batch.go:69    0x10021eeb0     a90807e0        STP (R0, R1), 128(RSP)
  search_batch.go:69    0x10021eeb4     390243e2        MOVB R2, 144(RSP)
  search_batch.go:69    0x10021eeb8     390247e3        MOVB R3, 145(RSP)
  search_batch.go:71    0x10021eebc     f94073e3        MOVD 224(RSP), R3
  search_batch.go:71    0x10021eec0     f100407f        CMP $16, R3
  search_batch.go:71    0x10021eec4     5400012b        BLT 9(PC)
  search_batch.go:71    0x10021eec8     f94067e0        MOVD 200(RSP), R0
  search_batch.go:71    0x10021eecc     3941000c        MOVBU 64(R0), R12
  search_batch.go:71    0x10021eed0     360000ec        TBZ $0, R12, 7(PC)
  search_batch.go:71    0x10021eed4     3941040c        MOVBU 65(R0), R12
  search_batch.go:71    0x10021eed8     370000ac        TBNZ $0, R12, 5(PC)
  search_batch.go:71    0x10021eedc     3941080c        MOVBU 66(R0), R12
  search_batch.go:71    0x10021eee0     d240018c        EOR $1, R12, R12
  search_batch.go:71    0x10021eee4     14000003        JMP 3(PC)
  search_batch.go:85    0x10021eee8     f94067e0        MOVD 200(RSP), R0
  search_batch.go:71    0x10021eeec     aa1f03ec        MOVD ZR, R12
  search_batch.go:71    0x10021eef0     3903c42c        MOVB R12, 241(R1)
  search_batch.go:72    0x10021eef4     f9406bec        MOVD 208(RSP), R12
  search_batch.go:72    0x10021eef8     f940398d        MOVD 112(R12), R13
  search_batch.go:72    0x10021eefc     f0ffffae        ADRP -36864(PC), R14
  search_batch.go:72    0x10021ef00     910601ce        ADD $384, R14, R14
  search_batch.go:72    0x10021ef04     910203e1        ADD $128, RSP, R1
  search_batch.go:72    0x10021ef08     a90987ee        STP (R14, R1), 152(RSP)
  search_batch.go:72    0x10021ef0c     f90057ed        MOVD R13, 168(RSP)
  search_batch.go:72    0x10021ef10     910263ed        ADD $152, RSP, R13
  search_batch.go:72    0x10021ef14     f9005bed        MOVD R13, 176(RSP)
  search_batch.go:72    0x10021ef18     b24003ed        ORR $1, ZR, R13
  search_batch.go:72    0x10021ef1c     3901bfed        MOVB R13, 111(RSP)
  search_batch.go:76    0x10021ef20     540007cb        BLT 62(PC)
  search_batch.go:85    0x10021ef24     a940080d        LDP (R0), (R13, R2)
  search_batch.go:85    0x10021ef28     f9414d8e        MOVD 664(R12), R14
  search_batch.go:85    0x10021ef2c     eb0d01df        CMP R13, R14
  search_batch.go:85    0x10021ef30     54000040        BEQ 2(PC)
  search_batch.go:85    0x10021ef34     aa1f03e2        MOVD ZR, R2
  search_batch.go:86    0x10021ef38     394423ea        MOVBU 264(RSP), R10
  search_batch.go:86    0x10021ef3c     aa0a03ed        MOVD R10, R13
  search_batch.go:86    0x10021ef40     3400044d        CBZW R13, 34(PC)
  search_batch.go:86    0x10021ef44     54000421        BNE 33(PC)
  search_batch.go:86    0x10021ef48     3941804e        MOVBU 96(R2), R14
  search_batch.go:86    0x10021ef4c     360003ee        TBZ $0, R14, 31(PC)
  search_batch.go:86    0x10021ef50     394247ee        MOVBU 145(RSP), R14
  search_batch.go:86    0x10021ef54     370003ae        TBNZ $0, R14, 29(PC)
  search_batch.go:92    0x10021ef58     71001dbf        CMPW $7, R13
  search_batch.go:92    0x10021ef5c     540002e1        BNE 23(PC)
  search_batch.go:92    0x10021ef60     3941844d        MOVBU 97(R2), R13
  search_batch.go:92    0x10021ef64     370002ad        TBNZ $0, R13, 21(PC)
  search_batch.go:93    0x10021ef68     f9403d80        MOVD 120(R12), R0
  search_batch.go:93    0x10021ef6c     f9406fe2        MOVD 216(RSP), R2
  search_batch.go:93    0x10021ef70     f94077e4        MOVD 232(RSP), R4
  search_batch.go:93    0x10021ef74     f9407be5        MOVD 240(RSP), R5
  search_batch.go:93    0x10021ef78     f9407fe6        MOVD 248(RSP), R6
  search_batch.go:93    0x10021ef7c     f94083e7        MOVD 256(RSP), R7
  search_batch.go:93    0x10021ef80     aa1f03e8        MOVD ZR, R8
  search_batch.go:93    0x10021ef84     aa1f03e9        MOVD ZR, R9
  search_batch.go:93    0x10021ef88     aa1f03ea        MOVD ZR, R10
  search_batch.go:93    0x10021ef8c     f9408beb        MOVD 272(RSP), R11
  search_batch.go:93    0x10021ef90     97fffd58        CALL github.com/typomaker/ruleix.batchLocalSearch[go.shape.struct { github.com/typomaker/ruleix_test.productionDumpOffer; CustomerUUID github.com/google/uuid.UUID "json:\"customer_uuid\""; Activity github.com/typomaker/ruleix_test.productionDumpRange "json:\"activity\""; SlotTime github.com/typomaker/ruleix_test.productionDumpRange "json:\"slot_time\"" },go.shape.[16]uint8](SB)
  search_batch.go:93    0x10021ef94     3901b7e0        MOVB R0, 109(RSP)
  search_batch.go:93    0x10021ef98     3901bfff        MOVB ZR, 111(RSP)
  search_batch.go:93    0x10021ef9c     f9405bfa        MOVD 176(RSP), R26
  search_batch.go:93    0x10021efa0     f940034c        MOVD (R26), R12
  search_batch.go:93    0x10021efa4     d63f0180        CALL (R12)
  search_batch.go:93    0x10021efa8     3941b7e0        MOVBU 109(RSP), R0
  search_batch.go:93    0x10021efac     f85f83fd        MOVD -8(RSP), R29
  search_batch.go:93    0x10021efb0     f84c07fe        MOVD.P 192(RSP), R30
  search_batch.go:93    0x10021efb4     d65f03c0        RET
  search_batch.go:85    0x10021efb8     f9003fe2        MOVD R2, 120(RSP)
  search_batch.go:96    0x10021efbc     aa1f03e4        MOVD ZR, R4
  search_batch.go:96    0x10021efc0     aa1f03e5        MOVD ZR, R5
  search_batch.go:92    0x10021efc4     1400006f        JMP 111(PC)
  search_batch.go:87    0x10021efc8     f9403d80        MOVD 120(R12), R0
  search_batch.go:87    0x10021efcc     f9406fe2        MOVD 216(RSP), R2
  search_batch.go:87    0x10021efd0     f94077e4        MOVD 232(RSP), R4
  search_batch.go:87    0x10021efd4     f9407be5        MOVD 240(RSP), R5
  search_batch.go:87    0x10021efd8     f9407fe6        MOVD 248(RSP), R6
  search_batch.go:87    0x10021efdc     f94083e7        MOVD 256(RSP), R7
  search_batch.go:87    0x10021efe0     aa1f03e8        MOVD ZR, R8
  search_batch.go:87    0x10021efe4     aa1f03e9        MOVD ZR, R9
  search_batch.go:87    0x10021efe8     aa1f03ea        MOVD ZR, R10
  search_batch.go:87    0x10021efec     f9408beb        MOVD 272(RSP), R11
  search_batch.go:87    0x10021eff0     97fffd40        CALL github.com/typomaker/ruleix.batchLocalSearch[go.shape.struct { github.com/typomaker/ruleix_test.productionDumpOffer; CustomerUUID github.com/google/uuid.UUID "json:\"customer_uuid\""; Activity github.com/typomaker/ruleix_test.productionDumpRange "json:\"activity\""; SlotTime github.com/typomaker/ruleix_test.productionDumpRange "json:\"slot_time\"" },go.shape.[16]uint8](SB)
  search_batch.go:87    0x10021eff4     3901b7e0        MOVB R0, 109(RSP)
  search_batch.go:87    0x10021eff8     3901bfff        MOVB ZR, 111(RSP)
  search_batch.go:87    0x10021effc     f9405bfa        MOVD 176(RSP), R26
  search_batch.go:87    0x10021f000     f940034c        MOVD (R26), R12
  search_batch.go:87    0x10021f004     d63f0180        CALL (R12)
  search_batch.go:87    0x10021f008     3941b7e0        MOVBU 109(RSP), R0
  search_batch.go:87    0x10021f00c     f85f83fd        MOVD -8(RSP), R29
  search_batch.go:87    0x10021f010     f84c07fe        MOVD.P 192(RSP), R30
  search_batch.go:87    0x10021f014     d65f03c0        RET
  search_batch.go:77    0x10021f018     f100147f        CMP $5, R3
  search_batch.go:77    0x10021f01c     5400044b        BLT 34(PC)
  search_batch.go:77    0x10021f020     394423ed        MOVBU 264(RSP), R13
  search_batch.go:77    0x10021f024     71001dbf        CMPW $7, R13
  search_batch.go:77    0x10021f028     540003e1        BNE 31(PC)
  search_batch.go:78    0x10021f02c     a940080d        LDP (R0), (R13, R2)
  search_batch.go:78    0x10021f030     f941498e        MOVD 656(R12), R14
  search_batch.go:78    0x10021f034     eb0d01df        CMP R13, R14
  search_batch.go:78    0x10021f038     54000040        BEQ 2(PC)
  search_batch.go:78    0x10021f03c     aa1f03e2        MOVD ZR, R2
  search_batch.go:78    0x10021f040     54000321        BNE 25(PC)
  search_batch.go:78    0x10021f044     3941a44d        MOVBU 105(R2), R13
  search_batch.go:78    0x10021f048     340002ed        CBZW R13, 23(PC)
  search_batch.go:78    0x10021f04c     394247ed        MOVBU 145(RSP), R13
  search_batch.go:78    0x10021f050     370002ad        TBNZ $0, R13, 21(PC)
  search_batch.go:79    0x10021f054     f940358b        MOVD 104(R12), R11
  search_batch.go:79    0x10021f058     f9406fe4        MOVD 216(RSP), R4
  search_batch.go:79    0x10021f05c     aa0303e5        MOVD R3, R5
  search_batch.go:79    0x10021f060     f94077e6        MOVD 232(RSP), R6
  search_batch.go:79    0x10021f064     f9407be7        MOVD 240(RSP), R7
  search_batch.go:79    0x10021f068     f9407fe8        MOVD 248(RSP), R8
