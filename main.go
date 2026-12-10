package main

import (
	"fmt"
	"net"
)


var (
	debug   = false
	mixer1  = false
	padding = false
	r       = "12345678"
	// r = "1234567812345678123456781234567812345678123456781234567812345678"
)

func main() {
	fmt.Println(genExtraNonce2())
	// blockHeight = getHeight()
	cb := "01000000010000000000000000000000000000000000000000000000000000000000000000ffffffff370306f10e00047133176b044d27d2010c4a98706c00000000d0677b920a636b706f6f6c1375772f736f6c6f2e636b706f6f6c2e6f72672ffffffffe032ba54e1200000000160014997045d5d5c4795c6977dc7c06edc712bb0bad0654a55f000000000016001451ed61d2f6aa260cc72cdf743e4e436a82c010270000000000000000266a24aa21a9edece78ba35e5c4a433c66eee678fef7b0d40c311e72e491f5e0f96277b20c3b3105f10e00"
	_ = cb
	e := "\x01\x00\x00\x00\x01\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\xff\xff\xff\xff7\x03\x06\xf1\x0e\x00\x04q3\x17k\x04M'\xd2\x01\x0cJ\x98pl\x00\x00\x00\x00\xd0g{\x92\nckpool\x13uw/solo.ckpool.org/\xff\xff\xff\xfe\x03+\xa5N\x12\x00\x00\x00\x00\x16\x00\x14\x99pE\xd5\xd5\xc4y\\iw\xdc|\x06\xed\xc7\x12\xbb\x0b\xad\x06T\xa5_\x00\x00\x00\x00\x00\x16\x00\x14Q\xeda\xd2\xf6\xaa&\x0c\xc7,\xdft>NCj\x82\xc0\x10'\x00\x00\x00\x00\x00\x00\x00\x00&j$\xaa!\xa9\xed\xec\xe7\x8b\xa3^\\JC<f\xee\xe6x\xfe\xf7\xb0\xd4\x0c1\x1er\xe4\x91\xf5\xe0\xf9bw\xb2\x0c;1\x05\xf1\x0e\x00"
	cb = "123"
	// fmt.Println(string(unhexlify(e)))
	fmt.Println(doubleSha256((cb)))
	fmt.Println(doubleSha256(((e))))
	fmt.Println(newNonce())
	listener()

	// var x string
	// if !debug && mixer1 {
	// 	fmt.Scanln("%s", x)
	// 	initHash(x, 2)
	// } else {
	// 	initHash(r, 2)
	// }
	
	// listener()
	// e := stringToBitVec(sha256sum(("123")))
	// fmt.Println(e)
	// r = fmt.Sprintf("%x", r)
	// fmt.Println(r)
	// go server()
	// for {
	// 	time.Sleep(time.Second * 10)
	// }]
}

func initHash(input string, n int) {
	h := NewSHA256(input, n)
	// h.Encode(n)
	h.MultiHash()
	h.F.Fill()
	// h.F.Fill()
	// fmt.Println(h.F.VarToClauses)
	for h, g := range h.F.VarToClauses {
		_ = h
		// fmt.Println("Var:", h)
		if h == 63 || h == -63 {
			for i := 0; i < len(g); i++ {
				// if len(g) == 1 {
				fmt.Println("C:", g[i])
				// }
			}
		}
	}
	g := transform(h.F)
	fmt.Println("")
	g.Tour(g.Nodes[0])
	writeDIMACS("hash.dimacs", h.F)
}

func server() {
	conn, err := net.Dial("tcp", "127.0.0.1:5656")
	_ = err
	_ = conn
	x := make([]byte, 1024)
	_ = x
	// x := new([]byte
	n, err := conn.Read(x)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Printf("N: %d | X: %s\n", n, x)
}
