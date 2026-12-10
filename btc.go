package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"time"
)

//00000000000000000000 ~ 160 bits

/* Mining functionality */

var (
	conn    net.Conn
	tcpConn *net.TCPConn
	sock    *bufio.ReadWriter
	scanner *bufio.Scanner
)

var (
	blockHeight int

	job_id          string
	prevHash        string
	coinb1          string
	coinb2          string
	merkle_branch   []string
	version         string
	nbits           string
	ntime           string
	clean_jobs      bool
	setDifficulty   int
	extranonce1     string
	extranonce2     string
	extranonce2Size int
)

const (
	pool    = "solo.ckpool.org:3333"
	address = "bc1qn9cyt4w4c3u4c6thm37qdmw8z2ashtgxteakqp"
)

func getHeight() int {
	resp, err := http.Get("https://blockchain.info/latestblock")
	if err != nil {
		fmt.Println("http:", err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	_ = data
	// fmt.Println(string(data))
	h := new(Height)
	dec := json.NewDecoder(bytes.NewReader(data))
	for i := 0; dec.More(); i++ {
		t, err := dec.Token()
		_ = err
		// fmt.Printf("%T %v\n", t, t)
		val := fmt.Sprintf("%v\n", t)
		if strings.Contains(val, "height") {
			t, _ = dec.Token()
			// fmt.Printf("height: %T %v\n", t, t)
			x, err := strconv.Atoi(fmt.Sprintf("%v", t))
			if err != nil {
				fmt.Println(err)
			}
			return x
		} else {
			// fmt.Println(val)
		}
		// fmt.Println(t)
		if i > 7 {
			break
		}
	}
	err = json.NewDecoder(bytes.NewReader(data)).Decode(h)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(h.hash)
	return 0
}

func parseJSON(m map[string]any) {
	for k, v := range m {
		_ = v
		// fmt.Println(k, v)
		if k == "result" {
			i := m[k]
			z := reflect.ValueOf(i)
			v1, v2, v3 := z.Index(0), z.Index(1), z.Index(2)
			_ = v1
			// fmt.Println(z.Len(), v1, v2, v3)
			x := v2.Interface().(string)
			y := v3.Interface().(float64)
			extranonce1 = x
			extranonce2Size = int(y)
			// fmt.Println(extranonce1, extranonce2Size)
			// fmt.Println(z)
		}
	}
}

func startMining() {
	time.Sleep(time.Second * 5)
	target := getTarget()
	blockHeight = getHeight()
	extranonce2 = genExtraNonce2()
	var miningNonce string
	merkleRoot := setupRoot()
	var hash string
	var blockheader string
	for {
		miningNonce = newNonce()
		blockheader = version + prevHash + merkleRoot + ntime + nbits + miningNonce + "000000800000000000000000000000000000000000000000000000000000000000000000000000000000000080020000"
		hash = doubleSha256(blockheader)
		if strings.HasPrefix(hash, "00000000") {
			fmt.Println("Found hash in range:", hash)
		}
		hashInt, _ := strconv.ParseUint(hash, 16, 64)
		if hashInt < uint64(target) {
			miningSubmit(address, job_id, extranonce2, ntime, miningNonce)
		}
	}
}

/* Calculate merkle root */
func setupRoot() string {
	// target :=
	// randInt := rand.Uint32()
	// hex := strconv.FormatInt(int64(randInt), 16)
	// fmt.Println(strconv.ParseInt("1701f0a3", 16, 32))
	// fmt.Println(hex)
	coinbase := coinb1 + extranonce1 + extranonce2 + coinb2
	_ = coinbase
	var merkleRoot string
	for i := 0; i < len(merkle_branch); i++ {
		merkleRoot = doubleSha256(merkleRoot + merkle_branch[i])
	}
	return merkleRoot
}

/*  */
func listener() {
	poolConnect()
	newReadWriter(tcpConn)
	//https://go.dev/blog/strings
	miningSubscribe()
	result := readJSON()
	// fmt.Println(result, len(result))
	parseJSON(result)
	miningAuthorize(address, "password")
	go listenerLoop()
	startMining()
	// for {
	// 	time.Sleep(time.Second * 5)
	// 	// miningSubmit(address, job_id, genExtraNonce2(), ntime, newNonce())
	// }
}

func listenerLoop() {
	var m map[string]any
	for {
		time.Sleep(time.Second * 2)
		m = readJSON()
		// fmt.Println(m)
		switch m["method"] {
		case "mining.notify":
			updateParams(m)
		case "mining.set_difficulty":
			x := reflect.ValueOf(m["params"])
			f := int(x.Index(0).Interface().(float64))
			setDifficulty = f
		default:
			l := len(m)
			switch int(m["id"].(float64)) {
			case 1: //error
				fmt.Println(1)
			case 2: //no error
				fmt.Println(2)
			default:
				fmt.Println(m, m["id"])
			}
			//
			if l == 3 {
				if m["error"] != nil {
					fmt.Println("Error:", m, l)
				} else {

				}
			} else {
				fmt.Println("Unkown response:", m)
			}
		}
	}
}

/* Update the main working variables */
func updateParams(j map[string]any) {
	// x := j["params"]
	// fmt.Println("params->", x)
	for k, v := range j {
		switch k {
		case "params":
			i := j[k]
			z := reflect.ValueOf(i)
			v1, v2, v3, v4, v5, v6, v7, v8, v9 := z.Index(0), z.Index(1), z.Index(2), z.Index(3), z.Index(4), z.Index(5), z.Index(6), z.Index(7), z.Index(8)
			// fmt.Println(z.Len(), v1, v2, v3, v4, v5, v6, v7, v8, v9)
			p := prevHash
			check := v2.Interface().(string)
			if p != check { //new value, update everything
				job_id = v1.Interface().(string)
				prevHash = v2.Interface().(string)
				coinb1 = v3.Interface().(string)
				coinb2 = v4.Interface().(string)
				// merkle_branch = v5.Interface().([]string)
				e5 := v5.Elem()
				for f := 0; f < e5.Len(); f++ {
					r := e5.Index(f)
					l := r.Interface().(string)
					merkle_branch = append(merkle_branch, l)
				}
				// fmt.Println(e5.Len(), e5.Index(0), e5.Index(1))
				version = v6.Interface().(string)
				nbits = v7.Interface().(string)
				ntime = v8.Interface().(string)
				clean_jobs = v9.Interface().(bool)
			}
		case "id":
			if v != nil {
				fmt.Println(v)
			}
		case "method":
			// fmt.Println(v)
		default:
			fmt.Println("updateParams:", k, v)
		}
		// switch j[k].(type) {
		// case []interface{}:
		// case string:
		// default:
		// 	fmt.Println("Default:")
		// }
	}
}

/* Send */

func miningSubscribe() {
	init := "{\"id\": 1, \"method\": \"mining.subscribe\", \"params\": []}\x0a"
	writeString(init)
	// req := map[string]interface{}{"id": 1, "method": "mining.subscribe", "params": []string{""}}
	// enc := json.NewEncoder(sock.Writer)
	// enc.Encode(&req)
}

func miningAuthorize(user string, pass string) {
	id := 2
	init := fmt.Sprintf(`{"params": ["%s", "%s"], "id": %d, "method": "mining.authorize"}`, user, pass, id) + "\x0a"
	writeString(init)
}

func miningSubmit(address string, job_id string, extranonce2 string, ntime string, nonce string) {
	id := 1
	init := fmt.Sprintf(`{"params": ["%s", "%s", "%s", "%s", "%s"], "id": %d, "method": "mining.submit"}`, address, job_id, extranonce2, ntime, nonce, id) + "\x0a"
	writeString(init)
	/* Responses
	[23 Above target

	*/
}

/* Receive */

func miningSetDiff() map[string]interface{} {
	resp := map[string]interface{}{}
	rec, _, _ := sock.Reader.ReadLine()
	// fmt.Println(string(rec))
	dec := json.NewDecoder(bytes.NewReader(rec))
	dec.Decode(&resp)
	return resp
}

func miningNotify() map[string]interface{} {
	resp := map[string]interface{}{}

	return resp
}

func poolConnect() {
	var err error
	conn, err = net.Dial("tcp", pool)
	if err != nil {
		fmt.Println("Listener:", err)
	}
	tcpConn, _ = conn.(*net.TCPConn)
	tcpConn.SetNoDelay(true)
}

func newReadWriter(c net.Conn) {
	sock = bufio.NewReadWriter(bufio.NewReader(c), bufio.NewWriter(c))
	scanner = bufio.NewScanner(sock.Reader)
}

func writeString(s string) {
	writeData([]byte(s))
}

func writeData(data []byte) {
	sock.Writer.Write(data)
	sock.Writer.Flush()
}

type Resp struct {
	Error  error `json:"error"`
	ID     int   `json:"id"`
	Result struct {
		sub   []string
		nonce string
		size  int
	} `json:"result"`
}

func readJSON() map[string]any {
	resp := map[string]any{}
	rec, _, _ := sock.Reader.ReadLine()
	// fmt.Println(string(rec))
	dec := json.NewDecoder(bytes.NewReader(rec))
	dec.Decode(&resp)
	return resp
}

func readData(r *bufio.Reader) []byte {
	var err error
	b, err := io.ReadAll(r)
	_ = b
	// fmt.Println(b, err)
	x := make([]byte, 0)
	buf := make([]byte, 512)
	_, err = r.Read(buf)
	if err != nil {
		fmt.Println(err)
	}
	// fmt.Println(buf)
	return x
}

type MiningNotify struct {
}

type Height struct {
	hash        string    `json:"hash"`
	time        int       `json:"time"`
	block_index int       `json:"block_index"`
	height      int       `json:"height"`
	txIndices   []float32 `json:"txIndexes"`
}

/*
b'{"result":false,"error":"Empty workername parameter","id":2}\n'

Target: 00000000000000000001f0a30000000000000000000000000000000000000000 |
Extranonce2: 00000000045ffda8 |
Coinbase: 01000000010000000000000000000000000000000000000000000000000000000000000000ffffffff3703ecf00e000443f9166b04d6ac99030ccac2656c00000000045ffda80a636b706f6f6c1375772f736f6c6f2e636b706f6f6c2e6f72672ffffffffe030763b41200000000160014997045d5d5c4795c6977dc7c06edc712bb0bad06e0b861000000000016001451ed61d2f6aa260cc72cdf743e4e436a82c010270000000000000000266a24aa21a9ed1ed3fb71a9c53c12f6df0435e90995101dd520e84ec862b8a53b91f1231d668eebf00e00 |
Merkle: 4e98b94eb87e426bb868e212e2f4742d4099771f36e1a14c562db3b8fac070b7 |
Nonce: 7aa56eff |
Blockheader: 20000000423e8aa71df6c073ac3d1d407d6ca8a6fb5d73c0000083e500000000000000004e98b94eb87e426bb868e212e2f4742d4099771f36e1a14c562db3b8fac070b76b16f9431701f0a37aa56eff000000800000000000000000000000000000000000000000000000000000000000000000000000000000000080020000

Target: 00000000000000000001f0a30000000000000000000000000000000000000000 |
Extranonce2: 00000000baebca4a |
Coinbase: 01000000010000000000000000000000000000000000000000000000000000000000000000ffffffff3703ecf00e000461f9166b04f6708b030cdeca656c00000000baebca4a0a636b706f6f6c1375772f736f6c6f2e636b706f6f6c2e6f72672ffffffffe037d0fb61200000000160014997045d5d5c4795c6977dc7c06edc712bb0bad069fc161000000000016001451ed61d2f6aa260cc72cdf743e4e436a82c010270000000000000000266a24aa21a9ed628883d1316603b0a65bd774bc2ba9aecce071596b4de12f932c936759e71133ebf00e00 |
Merkle: 85f79973b32218cd187a945949cf520d179c86f8a2c34b7e5a24ab03fcd43eed |
Nonce: 5125c068 |
Blockheader: 20000000423e8aa71df6c073ac3d1d407d6ca8a6fb5d73c0000083e5000000000000000085f79973b32218cd187a945949cf520d179c86f8a2c34b7e5a24ab03fcd43eed6b16f9611701f0a35125c068000000800000000000000000000000000000000000000000000000000000000000000000000000000000000080020000



*/
