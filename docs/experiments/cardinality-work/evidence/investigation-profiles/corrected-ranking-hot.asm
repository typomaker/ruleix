  all_empty_ranking.go:66	0x1012239b4		f9405421		MOVD 168(R1), R1
  all_empty_ranking.go:66	0x1012239b8		97ffeeea		CALL github.com/typomaker/ruleix.(*allRule[go.shape.[2]int]).childExecution(SB)
  all_empty_ranking.go:66	0x1012239bc		a9410003		LDP 16(R0), (R3, R0)
  all_empty_ranking.go:66	0x1012239c0		b40002a3		CBZ R3, 21(PC)
  all_empty_ranking.go:67	0x1012239c4		910423fb		ADD $264, RSP, R27
  all_empty_ranking.go:67	0x1012239c8		3dc00360		FMOVQ (R27), F0
  all_empty_ranking.go:67	0x1012239cc		f9400c62		MOVD 24(R3), R2
  all_empty_ranking.go:67	0x1012239d0		3c8083e0		FMOVQ F0, 8(RSP)
  all_empty_ranking.go:67	0x1012239d4		f94097e1		MOVD 296(RSP), R1
  all_empty_ranking.go:67	0x1012239d8		d63f0040		CALL (R2)
  all_empty_ranking.go:67	0x1012239dc		360001c1		TBZ $0, R1, 14(PC)
  all_empty_ranking.go:68	0x1012239e0		d001651b		ADRP 46800896(PC), R27
  all_empty_ranking.go:68	0x1012239e4		b9443367		MOVWU 1072(R27), R7
  all_empty_ranking.go:68	0x1012239e8		35000067		CBNZW R7, 3(PC)
  all_empty_ranking.go:68	0x1012239ec		f94073e7		MOVD 224(RSP), R7
  all_empty_ranking.go:68	0x1012239f0		14000005		JMP 5(PC)
  all_empty_ranking.go:68	0x1012239f4		f94073e7		MOVD 224(RSP), R7
  all_empty_ranking.go:68	0x1012239f8		f94000e8		MOVD (R7), R8
  all_empty_ranking.go:68	0x1012239fc		97b9a629		CALL runtime.gcWriteBarrier2(SB)
  all_empty_ranking.go:68	0x101223a00		a9002320		STP (R0, R8), (R25)
  all_empty_ranking.go:68	0x101223a04		f90000e0		MOVD R0, (R7)
  all_empty_ranking.go:84	0x101223a14		f94093e4		MOVD 288(RSP), R4
  all_empty_ranking.go:84	0x101223a18		f9406080		MOVD 192(R4), R0
  all_empty_ranking.go:84	0x101223a1c		910423fb		ADD $264, RSP, R27
  all_empty_ranking.go:84	0x101223a20		3dc00360		FMOVQ (R27), F0
  all_empty_ranking.go:84	0x101223a24		3c8083e0		FMOVQ F0, 8(RSP)
  all_empty_ranking.go:84	0x101223a28		f94047e1		MOVD 136(RSP), R1
  all_empty_ranking.go:84	0x101223a2c		f9405fe2		MOVD 184(RSP), R2
  all_empty_ranking.go:84	0x101223a30		f94097e3		MOVD 296(RSP), R3
  all_empty_ranking.go:84	0x101223a34		97fff67f		CALL github.com/typomaker/ruleix.estimateCardinalityForPlan[go.shape.[2]int](SB)
  all_empty_ranking.go:84	0x101223a38		36000341		TBZ $0, R1, 26(PC)
  all_empty_ranking.go:85	0x101223a3c		b40007e0		CBZ R0, 63(PC)
  all_empty_ranking.go:88	0x101223a40		f94073e7		MOVD 224(RSP), R7
  all_empty_ranking.go:88	0x101223a44		f90004e0		MOVD R0, 8(R7)
  all_empty_ranking.go:91	0x101223a48		f100041f		CMP $1, R0
  all_empty_ranking.go:91	0x101223a4c		54000261		BNE 19(PC)
  all_empty_ranking.go:91	0x101223a50		f9408fe0		MOVD 280(RSP), R0
  all_empty_ranking.go:91	0x101223a54		39418007		MOVBU 96(R0), R7
  all_empty_ranking.go:91	0x101223a58		36000427		TBZ $0, R7, 33(PC)
  all_empty_ranking.go:92	0x101223a5c		f94093e7		MOVD 288(RSP), R7
  all_empty_ranking.go:92	0x101223a60		f94054e1		MOVD 168(R7), R1
  all_empty_ranking.go:92	0x101223a64		910423fb		ADD $264, RSP, R27
  all_empty_ranking.go:92	0x101223a68		3dc00360		FMOVQ (R27), F0
  all_empty_ranking.go:92	0x101223a6c		3c8083e0		FMOVQ F0, 8(RSP)
  all_empty_ranking.go:92	0x101223a70		f9403be7		MOVD 112(RSP), R7
  all_empty_ranking.go:92	0x101223a74		910004e6		ADD $1, R7, R6
  all_empty_ranking.go:92	0x101223a78		f94097e2		MOVD 296(RSP), R2
  all_empty_ranking.go:92	0x101223a7c		f9409be3		MOVD 304(RSP), R3
  all_empty_ranking.go:92	0x101223a80		f9409fe4		MOVD 312(RSP), R4
  all_empty_ranking.go:92	0x101223a84		f940a3e5		MOVD 320(RSP), R5
  all_empty_ranking.go:92	0x101223a88		97fff052		CALL github.com/typomaker/ruleix.(*allRule[go.shape.[2]int]).checkSingletonTail(SB)
  all_empty_ranking.go:92	0x101223a8c		370003c0		TBNZ $0, R0, 30(PC)
  all_empty_ranking.go:66	0x101223a90		f9408fe0		MOVD 280(RSP), R0
  all_empty_ranking.go:92	0x101223a94		14000012		JMP 18(PC)
  all_empty_ranking.go:66	0x101223a98		f9408fe0		MOVD 280(RSP), R0
  all_empty_ranking.go:91	0x101223a9c		14000010		JMP 16(PC)
  all_empty_ranking.go:99	0x101223aa0		f94047e0		MOVD 136(RSP), R0
  all_empty_ranking.go:99	0x101223aa4		b40000a0		CBZ R0, 5(PC)
  all_empty_ranking.go:99	0x101223aa8		f9400401		MOVD 8(R0), R1
  all_empty_ranking.go:99	0x101223aac		f94093e2		MOVD 288(RSP), R2
  all_empty_ranking.go:99	0x101223ab0		f9425440		MOVD 1192(R2), R0
  all_empty_ranking.go:99	0x101223ab4		97b7dc67		CALL runtime.assertE2I2(SB)
  all_empty_ranking.go:99	0x101223ab8		b4000100		CBZ R0, 8(PC)
  all_empty_ranking.go:99	0x101223abc		910423fb		ADD $264, RSP, R27
  all_empty_ranking.go:99	0x101223ac0		3dc00360		FMOVQ (R27), F0
  all_empty_ranking.go:99	0x101223ac4		f9400c01		MOVD 24(R0), R1
  all_empty_ranking.go:99	0x101223ac8		3c8083e0		FMOVQ F0, 8(RSP)
  all_empty_ranking.go:99	0x101223acc		f9405fe0		MOVD 184(RSP), R0
  all_empty_ranking.go:99	0x101223ad0		d63f0020		CALL (R1)
  all_empty_ranking.go:99	0x101223ad4		370003a0		TBNZ $0, R0, 29(PC)
  all_empty_ranking.go:66	0x101223ad8		f9408fe0		MOVD 280(RSP), R0
  all_empty_ranking.go:66	0x101223adc		f94093e1		MOVD 288(RSP), R1
  all_empty_ranking.go:84	0x101223afc		f94097e9		MOVD 296(RSP), R9
  all_empty_ranking.go:99	0x101223b00		17ffff9d		JMP -99(PC)
  all_empty_ranking.go:93	0x101223b04		37000121		TBNZ $0, R1, 9(PC)
  all_empty_ranking.go:96	0x101223b24		1400000d		JMP 13(PC)
  all_empty_ranking.go:94	0x101223b28		aa1f03e0		MOVD ZR, R0
  all_empty_ranking.go:94	0x101223b2c		a97ffbfd		LDP -8(RSP), (R29, R30)
  all_empty_ranking.go:94	0x101223b30		910403ff		ADD $256, RSP, RSP
  all_empty_ranking.go:94	0x101223b34		d65f03c0		RET
  all_empty_ranking.go:86	0x101223b38		aa1f03e0		MOVD ZR, R0
  all_empty_ranking.go:86	0x101223b3c		a97ffbfd		LDP -8(RSP), (R29, R30)
  all_empty_ranking.go:86	0x101223b40		910403ff		ADD $256, RSP, RSP
  all_empty_ranking.go:86	0x101223b44		d65f03c0		RET
  all_empty_ranking.go:100	0x101223b48		aa1f03e0		MOVD ZR, R0
  all_empty_ranking.go:100	0x101223b4c		a97ffbfd		LDP -8(RSP), (R29, R30)
  all_empty_ranking.go:100	0x101223b50		910403ff		ADD $256, RSP, RSP
  all_empty_ranking.go:100	0x101223b54		d65f03c0		RET
  all_empty_ranking.go:69	0x101223b90		f94073e7		MOVD 224(RSP), R7
  all_empty_ranking.go:69	0x101223b9c		f90004e0		MOVD R0, 8(R7)
  all_empty_ranking.go:70	0x101223ba0		b40005a0		CBZ R0, 45(PC)
  all_empty_ranking.go:73	0x101223ba4		f100041f		CMP $1, R0
  all_empty_ranking.go:73	0x101223ba8		54000401		BNE 32(PC)
  all_empty_ranking.go:73	0x101223bac		f9408fe0		MOVD 280(RSP), R0
  all_empty_ranking.go:73	0x101223bb0		39418007		MOVBU 96(R0), R7
  all_empty_ranking.go:73	0x101223bb4		360003c7		TBZ $0, R7, 30(PC)
  all_empty_ranking.go:74	0x101223bb8		f94093e7		MOVD 288(RSP), R7
  all_empty_ranking.go:74	0x101223bbc		f94054e1		MOVD 168(R7), R1
  all_empty_ranking.go:74	0x101223bc0		910423fb		ADD $264, RSP, R27
  all_empty_ranking.go:74	0x101223bc4		3dc00360		FMOVQ (R27), F0
  all_empty_ranking.go:74	0x101223bc8		3c8083e0		FMOVQ F0, 8(RSP)
  all_empty_ranking.go:74	0x101223bcc		f9403be7		MOVD 112(RSP), R7
  all_empty_ranking.go:74	0x101223bd0		910004e6		ADD $1, R7, R6
  all_empty_ranking.go:74	0x101223bd4		f94097e2		MOVD 296(RSP), R2
  all_empty_ranking.go:74	0x101223bd8		f9409be3		MOVD 304(RSP), R3
  all_empty_ranking.go:74	0x101223bdc		f9409fe4		MOVD 312(RSP), R4
  all_empty_ranking.go:74	0x101223be0		f940a3e5		MOVD 320(RSP), R5
  all_empty_ranking.go:74	0x101223be4		97ffeffb		CALL github.com/typomaker/ruleix.(*allRule[go.shape.[2]int]).checkSingletonTail(SB)
  all_empty_ranking.go:74	0x101223be8		37000060		TBNZ $0, R0, 3(PC)
  all_empty_ranking.go:66	0x101223bec		f9408fe0		MOVD 280(RSP), R0
  all_empty_ranking.go:81	0x101223bf0		1400000f		JMP 15(PC)
  all_empty_ranking.go:75	0x101223bf4		37000121		TBNZ $0, R1, 9(PC)
  all_empty_ranking.go:78	0x101223c14		17ffffd1		JMP -47(PC)
  all_empty_ranking.go:76	0x101223c18		aa1f03e0		MOVD ZR, R0
  all_empty_ranking.go:76	0x101223c1c		a97ffbfd		LDP -8(RSP), (R29, R30)
  all_empty_ranking.go:76	0x101223c20		910403ff		ADD $256, RSP, RSP
  all_empty_ranking.go:76	0x101223c24		d65f03c0		RET
  all_empty_ranking.go:66	0x101223c28		f9408fe0		MOVD 280(RSP), R0
  all_empty_ranking.go:66	0x101223c2c		f94093e1		MOVD 288(RSP), R1
  all_empty_ranking.go:84	0x101223c4c		f94097e9		MOVD 296(RSP), R9
  all_empty_ranking.go:81	0x101223c50		17ffff49		JMP -183(PC)
  all_empty_ranking.go:71	0x101223c54		aa1f03e0		MOVD ZR, R0
  all_empty_ranking.go:71	0x101223c58		a97ffbfd		LDP -8(RSP), (R29, R30)
  all_empty_ranking.go:71	0x101223c5c		910403ff		ADD $256, RSP, RSP
  all_empty_ranking.go:71	0x101223c60		d65f03c0		RET
