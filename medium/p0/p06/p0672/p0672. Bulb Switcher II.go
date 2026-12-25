package p0672

/*



button      mask
0000  	000000000000
0001  	111111111111
0010  	101010101010
0011  	010101010101

0100  	010101010101
0101  	101010101010
0110  	111111111111
0111  	000000000000

1000  	010010010010
1001  	101101101101
1010  	111000111000
1011  	000111000111

1100  	000111000111
1101  	111000111000
1110  	101101101101
1111  	010010010010

*/

func flipLights(n, presses int) int {
	switch {
	case n == 1:
		if presses == 0 {
			return 1
		}
		return 2
	case n == 2:
		switch {
		case presses == 0:
			return 1
		case presses == 1:
			return 3
		}
		return 4
	default:
		switch {
		case presses == 0:
			return 1
		case presses == 1:
			return 4
		case presses == 2:
			return 7
		}
		return 8
	}
}
