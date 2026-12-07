package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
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
	job_id          string
	prevHash        string
	coinb1          string
	coinb2          string
	merkle_branch   []string
	version         string
	nbits           string
	ntime           string
	clean_jobs      bool
	extranonce1     string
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
		fmt.Println(k, v)
		if k == "result" {
			i := m[k]
			z := reflect.ValueOf(i)
			v1, v2, v3 := z.Index(0), z.Index(1), z.Index(2)
			fmt.Println(z.Len(), v1, v2, v3)
			x := v2.Interface().(string)
			y := v3.Interface().(float64)
			extranonce1 = x
			extranonce2Size = int(y)
			fmt.Println(extranonce1, extranonce2Size)
			fmt.Println(z)
		}
	}
}

func startMining() {
	setupRoot()
}

func setupRoot() {
	// target :=
	randInt := rand.Uint32()
	hex := strconv.FormatInt(int64(randInt), 16)
	fmt.Println(strconv.ParseInt("1701f0a3", 16, 32))
	fmt.Println(hex)

}

func listener() {
	poolConnect()
	newReadWriter(tcpConn)
	//https://go.dev/blog/strings
	miningSubscribe()
	result := readJSON()
	_ = result
	fmt.Println(result, len(result))
	parseJSON(result)
	return
	// parseJSON(result)
	startMining()
	// fmt.Println(result)
	// fmt.Println(readJSON())
	miningAuthorize(address, "password")
	// fmt.Println(readJSON())
	// fmt.Println(readJSON())
	var m map[string]any
	for {
		time.Sleep(time.Second * 1)
		m = readJSON()
		// fmt.Println(m["method"])
		switch m["method"] {
		case "mining.notify":
			updateParams(m)
		case "mining.set_difficulty":
			// fmt.Println(m)
		default:
			// fmt.Println(m)
		}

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

func updateParams(j map[string]any) {
	x := j["params"]
	fmt.Println("params->", x)
	for k, v := range j {
		fmt.Println(k, v)
		fmt.Println("V: ", j[k])
		fmt.Println(reflect.TypeOf(j[k]))

		// switch j[k].(type) {
		// case []interface{}:
		// case string:
		// default:
		// 	fmt.Println("Default:")
		// }
	}
}

func readData(r *bufio.Reader) []byte {
	var err error
	b, err := io.ReadAll(r)
	fmt.Println(b, err)
	x := make([]byte, 0)
	buf := make([]byte, 512)
	_, err = r.Read(buf)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(buf)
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

*/
