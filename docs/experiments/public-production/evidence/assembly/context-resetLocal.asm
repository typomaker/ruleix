TEXT github.com/typomaker/ruleix.(*bitmapPool).resetLocal(SB) /private/tmp/ruleix-public-production/context-prototype/candidate-src/bitmap_pool.go
  bitmap_pool.go:179    0x10019e8c0     f9400b90        MOVD 16(R28), R16
  bitmap_pool.go:179    0x10019e8c4     d100c3f1        SUB $48, RSP, R17
  bitmap_pool.go:179    0x10019e8c8     eb10023f        CMP R16, R17
  bitmap_pool.go:179    0x10019e8cc     54000c49        BLS 98(PC)
  bitmap_pool.go:179    0x10019e8d0     f8150ffe        MOVD.W R30, -176(RSP)
  bitmap_pool.go:179    0x10019e8d4     f81f83fd        MOVD R29, -8(RSP)
  bitmap_pool.go:179    0x10019e8d8     d10023fd        SUB $8, RSP, R29
  bitmap_pool.go:183    0x10019e8dc     f9005fe0        MOVD R0, 184(RSP)
  bitmap_pool.go:180    0x10019e8e0     780f101f        MOVH ZR, 241(R0)
  bitmap_pool.go:182    0x10019e8e4     9101e001        ADD $120, R0, R1
  bitmap_pool.go:182    0x10019e8e8     90002ddb        ADRP 5996544(PC), R27
  bitmap_pool.go:182    0x10019e8ec     b94a1362        MOVWU 2576(R27), R2
  bitmap_pool.go:182    0x10019e8f0     340000e2        CBZW R2, 7(PC)
  bitmap_pool.go:182    0x10019e8f4     f90023e1        MOVD R1, 64(RSP)
  bitmap_pool.go:182    0x10019e8f8     900028a0        ADRP 5324800(PC), R0
  bitmap_pool.go:182    0x10019e8fc     91396000        ADD $3672, R0, R0
  bitmap_pool.go:182    0x10019e900     97f9fde4        CALL runtime.wbZero(SB)
  bitmap_pool.go:183    0x10019e904     f9405fe0        MOVD 184(RSP), R0
  bitmap_pool.go:182    0x10019e908     f94023e1        MOVD 64(RSP), R1
  bitmap_pool.go:182    0x10019e90c     a9007c3f        STP (ZR, ZR), (R1)
  bitmap_pool.go:182    0x10019e910     a9017c3f        STP (ZR, ZR), 16(R1)
  bitmap_pool.go:182    0x10019e914     a9027c3f        STP (ZR, ZR), 32(R1)
  bitmap_pool.go:182    0x10019e918     f900183f        MOVD ZR, 48(R1)
  bitmap_pool.go:183    0x10019e91c     f9405801        MOVD 176(R0), R1
  bitmap_pool.go:183    0x10019e920     b4000201        CBZ R1, 16(PC)
  bitmap_pool.go:184    0x10019e924     90002ddb        ADRP 5996544(PC), R27
  bitmap_pool.go:184    0x10019e928     b94a1362        MOVWU 2576(R27), R2
  bitmap_pool.go:184    0x10019e92c     340000e2        CBZW R2, 7(PC)
  bitmap_pool.go:183    0x10019e930     f9001fe1        MOVD R1, 56(RSP)
  bitmap_pool.go:184    0x10019e934     f0002820        ADRP 5271552(PC), R0
  bitmap_pool.go:184    0x10019e938     91124000        ADD $1168, R0, R0
  bitmap_pool.go:184    0x10019e93c     97f9fdd5        CALL runtime.wbZero(SB)
  bitmap_pool.go:186    0x10019e940     f9405fe0        MOVD 184(RSP), R0
  bitmap_pool.go:184    0x10019e944     f9401fe1        MOVD 56(RSP), R1
  bitmap_pool.go:184    0x10019e948     a9007c3f        STP (ZR, ZR), (R1)
  bitmap_pool.go:184    0x10019e94c     a9017c3f        STP (ZR, ZR), 16(R1)
  bitmap_pool.go:184    0x10019e950     a9027c3f        STP (ZR, ZR), 32(R1)
  bitmap_pool.go:184    0x10019e954     a9037c3f        STP (ZR, ZR), 48(R1)
  bitmap_pool.go:184    0x10019e958     a9047c3f        STP (ZR, ZR), 64(R1)
  bitmap_pool.go:184    0x10019e95c     f900283f        MOVD ZR, 80(R1)
  bitmap_pool.go:186    0x10019e960     97fffe70        CALL github.com/typomaker/ruleix.(*bitmapPool).flushInspectorMetrics(SB)
  bitmap_pool.go:187    0x10019e964     f9405fe1        MOVD 184(RSP), R1
  bitmap_pool.go:187    0x10019e968     f9403421        MOVD 104(R1), R1
  bitmap_pool.go:187    0x10019e96c     910123e2        ADD $72, RSP, R2
  bitmap_pool.go:187    0x10019e970     a9007c5f        STP (ZR, ZR), (R2)
  bitmap_pool.go:187    0x10019e974     a9017c5f        STP (ZR, ZR), 16(R2)
  bitmap_pool.go:187    0x10019e978     a9027c5f        STP (ZR, ZR), 32(R2)
  bitmap_pool.go:187    0x10019e97c     a9037c5f        STP (ZR, ZR), 48(R2)
  bitmap_pool.go:187    0x10019e980     a9047c5f        STP (ZR, ZR), 64(R2)
  bitmap_pool.go:187    0x10019e984     a9057c5f        STP (ZR, ZR), 80(R2)
  bitmap_pool.go:187    0x10019e988     b00025a0        ADRP 4935680(PC), R0
  bitmap_pool.go:187    0x10019e98c     91294000        ADD $2640, R0, R0
  bitmap_pool.go:187    0x10019e990     97f9fd80        CALL runtime.mapIterStart(SB)
  bitmap_pool.go:187    0x10019e994     14000009        JMP 9(PC)
  bitmap_pool.go:187    0x10019e998     f9400060        MOVD (R3), R0
  bitmap_pool.go:187    0x10019e99c     f9001be0        MOVD R0, 48(RSP)
  bitmap_pool.go:188    0x10019e9a0     f9405fe1        MOVD 184(RSP), R1
  bitmap_pool.go:188    0x10019e9a4     94000be7        CALL github.com/typomaker/ruleix.(*localAllPlan).resetResults(SB)
  bitmap_pool.go:189    0x10019e9a8     f9401be2        MOVD 48(RSP), R2
  bitmap_pool.go:189    0x10019e9ac     3900e05f        MOVB ZR, 56(R2)
  bitmap_pool.go:187    0x10019e9b0     910123e0        ADD $72, RSP, R0
  bitmap_pool.go:187    0x10019e9b4     97f9fd93        CALL runtime.mapIterNext(SB)
  bitmap_pool.go:187    0x10019e9b8     a9448fe2        LDP 72(RSP), (R2, R3)
  bitmap_pool.go:187    0x10019e9bc     b5fffee2        CBNZ R2, -9(PC)
  bitmap_pool.go:191    0x10019e9c0     90002ddb        ADRP 5996544(PC), R27
  bitmap_pool.go:191    0x10019e9c4     b94a1362        MOVWU 2576(R27), R2
  bitmap_pool.go:191    0x10019e9c8     35000062        CBNZW R2, 3(PC)
  bitmap_pool.go:191    0x10019e9cc     f9405fe1        MOVD 184(RSP), R1
  bitmap_pool.go:191    0x10019e9d0     14000005        JMP 5(PC)
  bitmap_pool.go:191    0x10019e9d4     f9405fe1        MOVD 184(RSP), R1
  bitmap_pool.go:191    0x10019e9d8     f9403422        MOVD 104(R1), R2
  bitmap_pool.go:191    0x10019e9dc     97fba3ed        CALL runtime.gcWriteBarrier1(SB)
  bitmap_pool.go:191    0x10019e9e0     f9000322        MOVD R2, (R25)
  bitmap_pool.go:191    0x10019e9e4     f900343f        MOVD ZR, 104(R1)
  bitmap_pool.go:192    0x10019e9e8     f9403822        MOVD 112(R1), R2
  bitmap_pool.go:192    0x10019e9ec     91000442        ADD $1, R2, R2
  bitmap_pool.go:192    0x10019e9f0     f9003822        MOVD R2, 112(R1)
  bitmap_pool.go:193    0x10019e9f4     f9402c22        MOVD 88(R1), R2
  bitmap_pool.go:193    0x10019e9f8     f90017e2        MOVD R2, 40(RSP)
  bitmap_pool.go:193    0x10019e9fc     aa1f03e0        MOVD ZR, R0
  bitmap_pool.go:193    0x10019ea00     1400000a        JMP 10(PC)
  bitmap_pool.go:193    0x10019ea04     f90013e0        MOVD R0, 32(RSP)
  bitmap_pool.go:194    0x10019ea08     d37cec02        LSL $4, R0, R2
  bitmap_pool.go:194    0x10019ea0c     8b020842        ADD R2<<2, R2, R2
  bitmap_pool.go:194    0x10019ea10     8b020060        ADD R2, R3, R0
  bitmap_pool.go:194    0x10019ea14     94000c13        CALL github.com/typomaker/ruleix.(*localNodeCache).reset(SB)
  bitmap_pool.go:193    0x10019ea18     f94013e2        MOVD 32(RSP), R2
  bitmap_pool.go:193    0x10019ea1c     91000440        ADD $1, R2, R0
  bitmap_pool.go:194    0x10019ea20     f9405fe1        MOVD 184(RSP), R1
  bitmap_pool.go:193    0x10019ea24     f94017e2        MOVD 40(RSP), R2
  bitmap_pool.go:193    0x10019ea28     eb02001f        CMP R2, R0
  bitmap_pool.go:193    0x10019ea2c     540000aa        BGE 5(PC)
  bitmap_pool.go:194    0x10019ea30     a9451023        LDP 80(R1), (R3, R4)
  bitmap_pool.go:194    0x10019ea34     eb04001f        CMP R4, R0
  bitmap_pool.go:194    0x10019ea38     54fffe63        BCC -13(PC)
  bitmap_pool.go:194    0x10019ea3c     14000004        JMP 4(PC)
  bitmap_pool.go:196    0x10019ea40     f85f83fd        MOVD -8(RSP), R29
  bitmap_pool.go:196    0x10019ea44     f84b07fe        MOVD.P 176(RSP), R30
  bitmap_pool.go:196    0x10019ea48     d65f03c0        RET
  bitmap_pool.go:194    0x10019ea4c     97fba489        CALL runtime.panicBounds(SB)
  bitmap_pool.go:194    0x10019ea50     d503201f        NOOP
  bitmap_pool.go:179    0x10019ea54     f90007e0        MOVD R0, 8(RSP)
  bitmap_pool.go:179    0x10019ea58     aa1e03e3        MOVD R30, R3
  bitmap_pool.go:179    0x10019ea5c     97fb9c41        CALL runtime.morestack_noctxt.abi0(SB)
  bitmap_pool.go:179    0x10019ea60     f94007e0        MOVD 8(RSP), R0
  bitmap_pool.go:179    0x10019ea64     17ffff97        JMP github.com/typomaker/ruleix.(*bitmapPool).resetLocal(SB)
  bitmap_pool.go:179    0x10019ea68     00000000        ?
  bitmap_pool.go:179    0x10019ea6c     00000000        ?
