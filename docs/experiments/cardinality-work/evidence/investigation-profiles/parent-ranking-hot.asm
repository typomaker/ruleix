  all_empty_ranking.go:97	0x10120b8f8		b24003e7		ORR $1, ZR, R7
  all_empty_ranking.go:97	0x10120b8fc		14000002		JMP 2(PC)
  all_empty_ranking.go:97	0x10120b900		91000507		ADD $1, R8, R7
  all_empty_ranking.go:97	0x10120b904		eb07009f		CMP R7, R4
  all_empty_ranking.go:97	0x10120b908		5400052d		BLE 41(PC)
  all_empty_ranking.go:97	0x10120b90c		aa0703e8		MOVD R7, R8
  all_empty_ranking.go:98	0x10120b910		14000003		JMP 3(PC)
  all_empty_ranking.go:99	0x10120b914		f90001a7		MOVD R7, (R13)
  all_empty_ranking.go:98	0x10120b918		aa0c03e7		MOVD R12, R7
  all_empty_ranking.go:98	0x10120b91c		f10000ff		CMP $0, R7
  all_empty_ranking.go:98	0x10120b920		54ffff0d		BLE -8(PC)
  all_empty_ranking.go:98	0x10120b924		8b071469		ADD R7<<5, R3, R9
  all_empty_ranking.go:98	0x10120b928		a940ad2a		LDP 8(R9), (R10, R11)
  all_empty_ranking.go:98	0x10120b92c		d10004ec		SUB $1, R7, R12
  all_empty_ranking.go:98	0x10120b930		8b0c146d		ADD R12<<5, R3, R13
  all_empty_ranking.go:98	0x10120b934		a940bdae		LDP 8(R13), (R14, R15)
  all_empty_ranking.go:98	0x10120b938		eb0a01df		CMP R10, R14
  all_empty_ranking.go:98	0x10120b93c		54fffe29		BLS -15(PC)
  all_empty_ranking.go:98	0x10120b940		d37be8e7		LSL $5, R7, R7
  all_empty_ranking.go:98	0x10120b944		d37be990		LSL $5, R12, R16
  all_empty_ranking.go:99	0x10120b948		394061b1		MOVBU 24(R13), R17
  all_empty_ranking.go:99	0x10120b94c		f8706870		MOVD (R3)(R16), R16
  all_empty_ranking.go:99	0x10120b950		f8676867		MOVD (R3)(R7), R7
  all_empty_ranking.go:99	0x10120b954		39406133		MOVBU 24(R9), R19
  all_empty_ranking.go:99	0x10120b958		a900bd2e		STP (R14, R15), 8(R9)
  all_empty_ranking.go:99	0x10120b95c		39006131		MOVB R17, 24(R9)
  all_empty_ranking.go:99	0x10120b960		d00162fb		ADRP 46522368(PC), R27
  all_empty_ranking.go:99	0x10120b964		b943f36e		MOVWU 1008(R27), R14
  all_empty_ranking.go:99	0x10120b968		340000ee		CBZW R14, 7(PC)
  all_empty_ranking.go:99	0x10120b96c		f90073f0		MOVD R16, 224(RSP)
  all_empty_ranking.go:99	0x10120b970		f940012e		MOVD (R9), R14
  all_empty_ranking.go:99	0x10120b974		97ba064b		CALL runtime.gcWriteBarrier2(SB)
  all_empty_ranking.go:99	0x10120b978		f94073ef		MOVD 224(RSP), R15
  all_empty_ranking.go:99	0x10120b97c		a9003b2f		STP (R15, R14), (R25)
  all_empty_ranking.go:99	0x10120b980		aa0f03f0		MOVD R15, R16
  all_empty_ranking.go:99	0x10120b984		f9000130		MOVD R16, (R9)
  all_empty_ranking.go:99	0x10120b988		a900adaa		STP (R10, R11), 8(R13)
  all_empty_ranking.go:99	0x10120b98c		390061b3		MOVB R19, 24(R13)
  all_empty_ranking.go:99	0x10120b990		d00162fb		ADRP 46522368(PC), R27
  all_empty_ranking.go:99	0x10120b994		b943f369		MOVWU 1008(R27), R9
  all_empty_ranking.go:99	0x10120b998		34fffbe9		CBZW R9, -33(PC)
  all_empty_ranking.go:99	0x10120b99c		f94001a9		MOVD (R13), R9
  all_empty_ranking.go:99	0x10120b9a0		97ba0640		CALL runtime.gcWriteBarrier2(SB)
  all_empty_ranking.go:99	0x10120b9a4		a9002727		STP (R7, R9), (R25)
  all_empty_ranking.go:99	0x10120b9a8		17ffffdb		JMP -37(PC)
  all_empty_ranking.go:66	0x10120ba4c		f9405421		MOVD 168(R1), R1
  all_empty_ranking.go:66	0x10120ba50		97ffefa0		CALL github.com/typomaker/ruleix.(*allRule[go.shape.[2]int]).childExecution(SB)
  all_empty_ranking.go:66	0x10120ba54		a9410003		LDP 16(R0), (R3, R0)
  all_empty_ranking.go:66	0x10120ba58		b4000283		CBZ R3, 20(PC)
  all_empty_ranking.go:67	0x10120ba5c		3ccf83e0		FMOVQ 248(RSP), F0
  all_empty_ranking.go:67	0x10120ba60		f9400c62		MOVD 24(R3), R2
  all_empty_ranking.go:67	0x10120ba64		3c8083e0		FMOVQ F0, 8(RSP)
  all_empty_ranking.go:67	0x10120ba68		f9408fe1		MOVD 280(RSP), R1
  all_empty_ranking.go:67	0x10120ba6c		d63f0040		CALL (R2)
  all_empty_ranking.go:67	0x10120ba70		360001c1		TBZ $0, R1, 14(PC)
  all_empty_ranking.go:68	0x10120ba74		d00162fb		ADRP 46522368(PC), R27
  all_empty_ranking.go:68	0x10120ba78		b943f366		MOVWU 1008(R27), R6
  all_empty_ranking.go:68	0x10120ba7c		35000066		CBNZW R6, 3(PC)
  all_empty_ranking.go:68	0x10120ba80		f9406be6		MOVD 208(RSP), R6
  all_empty_ranking.go:68	0x10120ba84		14000005		JMP 5(PC)
  all_empty_ranking.go:68	0x10120ba88		f9406be6		MOVD 208(RSP), R6
  all_empty_ranking.go:68	0x10120ba8c		f94000c7		MOVD (R6), R7
  all_empty_ranking.go:68	0x10120ba90		97ba0604		CALL runtime.gcWriteBarrier2(SB)
  all_empty_ranking.go:68	0x10120ba94		a9001f20		STP (R0, R7), (R25)
  all_empty_ranking.go:68	0x10120ba98		f90000c0		MOVD R0, (R6)
  all_empty_ranking.go:79	0x10120baa8		f9408be4		MOVD 272(RSP), R4
  all_empty_ranking.go:79	0x10120baac		f9406080		MOVD 192(R4), R0
  all_empty_ranking.go:79	0x10120bab0		3ccf83e0		FMOVQ 248(RSP), F0
  all_empty_ranking.go:79	0x10120bab4		3c8083e0		FMOVQ F0, 8(RSP)
  all_empty_ranking.go:79	0x10120bab8		f9403fe1		MOVD 120(RSP), R1
  all_empty_ranking.go:79	0x10120babc		f94057e2		MOVD 168(RSP), R2
  all_empty_ranking.go:79	0x10120bac0		f9408fe3		MOVD 280(RSP), R3
  all_empty_ranking.go:79	0x10120bac4		97fff687		CALL github.com/typomaker/ruleix.estimateCardinalityForPlan[go.shape.[2]int](SB)
  all_empty_ranking.go:79	0x10120bac8		36000181		TBZ $0, R1, 12(PC)
  all_empty_ranking.go:80	0x10120bacc		b4000540		CBZ R0, 42(PC)
  all_empty_ranking.go:83	0x10120bad0		f9406be6		MOVD 208(RSP), R6
  all_empty_ranking.go:83	0x10120bad4		f90004c0		MOVD R0, 8(R6)
  all_empty_ranking.go:87	0x10120bad8		f100041f		CMP $1, R0
  all_empty_ranking.go:87	0x10120badc		540000a1		BNE 5(PC)
  all_empty_ranking.go:87	0x10120bae0		f94087e0		MOVD 264(RSP), R0
  all_empty_ranking.go:87	0x10120bae4		39418006		MOVBU 96(R0), R6
  all_empty_ranking.go:87	0x10120bae8		36000246		TBZ $0, R6, 18(PC)
  all_empty_ranking.go:87	0x10120baec		1400001b		JMP 27(PC)
  all_empty_ranking.go:66	0x10120baf0		f94087e0		MOVD 264(RSP), R0
  all_empty_ranking.go:87	0x10120baf4		1400000f		JMP 15(PC)
  all_empty_ranking.go:90	0x10120baf8		f9403fe0		MOVD 120(RSP), R0
  all_empty_ranking.go:90	0x10120bafc		b40000a0		CBZ R0, 5(PC)
  all_empty_ranking.go:90	0x10120bb00		f9400401		MOVD 8(R0), R1
  all_empty_ranking.go:90	0x10120bb04		f9408be2		MOVD 272(RSP), R2
  all_empty_ranking.go:90	0x10120bb08		f9424c40		MOVD 1176(R2), R0
  all_empty_ranking.go:90	0x10120bb0c		97b83c51		CALL runtime.assertE2I2(SB)
  all_empty_ranking.go:90	0x10120bb10		b40000e0		CBZ R0, 7(PC)
  all_empty_ranking.go:90	0x10120bb14		3ccf83e0		FMOVQ 248(RSP), F0
  all_empty_ranking.go:90	0x10120bb18		f9400c01		MOVD 24(R0), R1
  all_empty_ranking.go:90	0x10120bb1c		3c8083e0		FMOVQ F0, 8(RSP)
  all_empty_ranking.go:90	0x10120bb20		f94057e0		MOVD 168(RSP), R0
  all_empty_ranking.go:90	0x10120bb24		d63f0020		CALL (R1)
  all_empty_ranking.go:90	0x10120bb28		370002e0		TBNZ $0, R0, 23(PC)
  all_empty_ranking.go:66	0x10120bb2c		f94087e0		MOVD 264(RSP), R0
  all_empty_ranking.go:66	0x10120bb30		f9408be1		MOVD 272(RSP), R1
  all_empty_ranking.go:79	0x10120bb50		f9408fe9		MOVD 280(RSP), R9
  all_empty_ranking.go:79	0x10120bb54		17ffffae		JMP -82(PC)
  all_empty_ranking.go:98	0x10120bb5c		f94093e3		MOVD 288(RSP), R3
  all_empty_ranking.go:97	0x10120bb60		f94097e4		MOVD 296(RSP), R4
  all_empty_ranking.go:88	0x10120bb70		14000009		JMP 9(PC)
  all_empty_ranking.go:81	0x10120bb74		aa1f03e0		MOVD ZR, R0
  all_empty_ranking.go:81	0x10120bb78		f85f83fd		MOVD -8(RSP), R29
  all_empty_ranking.go:81	0x10120bb7c		f84f07fe		MOVD.P 240(RSP), R30
  all_empty_ranking.go:81	0x10120bb80		d65f03c0		RET
  all_empty_ranking.go:91	0x10120bb84		aa1f03e0		MOVD ZR, R0
  all_empty_ranking.go:91	0x10120bb88		f85f83fd		MOVD -8(RSP), R29
  all_empty_ranking.go:91	0x10120bb8c		f84f07fe		MOVD.P 240(RSP), R30
  all_empty_ranking.go:91	0x10120bb90		d65f03c0		RET
  all_empty_ranking.go:69	0x10120bbcc		f9406be6		MOVD 208(RSP), R6
  all_empty_ranking.go:69	0x10120bbd8		f90004c0		MOVD R0, 8(R6)
  all_empty_ranking.go:70	0x10120bbdc		b4000300		CBZ R0, 24(PC)
  all_empty_ranking.go:73	0x10120bbe0		f100041f		CMP $1, R0
  all_empty_ranking.go:73	0x10120bbe4		54000161		BNE 11(PC)
  all_empty_ranking.go:73	0x10120bbe8		f94087e0		MOVD 264(RSP), R0
  all_empty_ranking.go:73	0x10120bbec		39418006		MOVBU 96(R0), R6
  all_empty_ranking.go:73	0x10120bbf0		36000126		TBZ $0, R6, 9(PC)
  all_empty_ranking.go:98	0x10120bbf8		f94093e3		MOVD 288(RSP), R3
  all_empty_ranking.go:97	0x10120bbfc		f94097e4		MOVD 296(RSP), R4
  all_empty_ranking.go:74	0x10120bc0c		17ffffe2		JMP -30(PC)
  all_empty_ranking.go:66	0x10120bc10		f94087e0		MOVD 264(RSP), R0
  all_empty_ranking.go:66	0x10120bc14		f9408be1		MOVD 272(RSP), R1
  all_empty_ranking.go:79	0x10120bc34		f9408fe9		MOVD 280(RSP), R9
  all_empty_ranking.go:76	0x10120bc38		17ffff75		JMP -139(PC)
  all_empty_ranking.go:71	0x10120bc3c		aa1f03e0		MOVD ZR, R0
  all_empty_ranking.go:71	0x10120bc40		f85f83fd		MOVD -8(RSP), R29
  all_empty_ranking.go:71	0x10120bc44		f84f07fe		MOVD.P 240(RSP), R30
  all_empty_ranking.go:71	0x10120bc48		d65f03c0		RET
