package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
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
	job_id        string
	prevHash      string
	coinb1        string
	coinb2        string
	merkle_branch []string
	version       string
	nbits         string
	ntime         string
	clean_jobs    bool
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
			// x := []string(v.([]string))
			fmt.Println(v)
			a, _ := v.(string)
			fmt.Println(strings.Split(a, " "))

		}
	}
}

func startMining() {

}

func listener() {
	poolConnect()
	newReadWriter(tcpConn)
	//https://go.dev/blog/strings

	miningSubscribe(sock, "")
	result := readJSON()
	_ = result
	// parseJSON(result)
	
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
			fmt.Println(m)
		}
		
	}
}

/* Send */

func miningSubscribe(w io.ReadWriter, param string) {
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
	sock = bufio.NewReadWriter(bufio.NewReader(conn), bufio.NewWriter(conn))
	scanner = bufio.NewScanner(sock.Reader)
}

func writeString(s string) {
	writeData([]byte(s))
}

func writeData(data []byte) {
	sock.Writer.Write(data)
	sock.Writer.Flush()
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
	// job_id = j["params"]
	for k, v := range j {
		fmt.Println(k, v)
		if k == "result" {

		}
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
def get_current_block_height():
	# returns the current network height
	r = requests.get('https://blockchain.info/latestblock')
	return int(r.json()['height'])


def bitcoin_miner(t , restarted = False):

	target = (ctx.nbits[2:] + '00' * (int(ctx.nbits[:2], 16) - 3)).zfill(64)
	randInt = random.randint(0, 2**32-1)
	extranonce2 = hex(randInt)[2:].zfill(2 * ctx.extranonce2_size)

	coinbase = ctx.coinb1 + ctx.extranonce1 + extranonce2 + ctx.coinb2
	coinbase_hash_bin = hashlib.sha256(hashlib.sha256(binascii.unhexlify(coinbase)).digest()).digest()
	merkle_root = coinbase_hash_bin
	for h in ctx.merkle_branch:
		merkle_root = hashlib.sha256(hashlib.sha256(merkle_root + binascii.unhexlify(h)).digest()).digest()
	merkle_root = binascii.hexlify(merkle_root).decode()
	merkle_root = ''.join([merkle_root[i] + merkle_root[i + 1] for i in range(0 , len(merkle_root) , 2)][: :-1])
	work_on = get_current_block_height()
	ctx.nHeightDiff[work_on + 1] = 0
	_diff = int("00000000FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF" , 16)

	print(Fore.MAGENTA, '[', timer(), ']', Fore.YELLOW, '[*] Working to solve block with ', Fore.RED, 'height {}'.format(work_on + 1))
	while True:
		t.check_self_shutdown()
		if t.exit:
			break
		if ctx.prevhash != ctx.updatedPrevHash:
			logg('[*] New block {} detected on network '.format(ctx.prevhash))
			print(Fore.YELLOW, '[', timer(), ']', Fore.MAGENTA, '[*] New block {} detected on', Fore.BLUE, ' network '.format(ctx.prevhash))
			logg('[*] Best difficulty will trying to solve block {} was {}'.format(work_on + 1 , ctx.nHeightDiff[work_on + 1]))
			print(Fore.MAGENTA, '[', timer(), ']', Fore.GREEN, '[*] Best difficulty will trying to solve block', Fore.WHITE, '{}', Fore.BLUE, 'was {}'.format(work_on + 1, ctx.nHeightDiff[work_on + 1]))
			ctx.updatedPrevHash = ctx.prevhash
			bitcoin_miner(t , restarted = True)
			print(Back.YELLOW , Fore.MAGENTA , '[' , timer() , ']' , Fore.BLUE , 'Bitcoin Miner Restart Now...' , Style.RESET_ALL)
			continue

		nonce = hex(random.randint(0 , 2 ** 32 - 1))[2 :].zfill(8)  # nNonce   #hex(int(nonce,16)+1)[2:]
		blockheader = ctx.version + ctx.prevhash + merkle_root + ctx.ntime + ctx.nbits + nonce + '000000800000000000000000000000000000000000000000000000000000000000000000000000000000000080020000'
		hash = hashlib.sha256(hashlib.sha256(binascii.unhexlify(blockheader)).digest()).digest()

		hash = binascii.hexlify(hash).decode()
		if hash.startswith('0000000'):
			logg('[*] New hash: {} for block {}'.format(hash , work_on + 1))
			# print(Fore.MAGENTA, '[', timer() , ']', Fore.YELLOW, '[*] New hash:', Fore.WHITE, '{} for block', Fore.WHITE, {}'.format(hash , work_on + 1)
			print(Fore.MAGENTA, '[', timer(), ']', Fore.BLUE, 'Hash:', str(hash))
		this_hash = int(hash , 16)
		difficulty = _diff / this_hash
		if ctx.nHeightDiff[work_on + 1] < difficulty:
			ctx.nHeightDiff[work_on + 1] = difficulty
		if hash < target:
			logg('[*] Block {} solved.'.format(work_on + 1))
			print(Fore.MAGENTA , '[' , timer() , ']' , Fore.YELLOW , '[*] Block {} solved.'.format(work_on + 1))
			logg('[*] Block hash: {}'.format(hash))
			print(Fore.YELLOW)
			print(Fore.MAGENTA , '[' , timer() , ']' , Fore.YELLOW , '[*] Block hash: {}'.format(hash))
			logg('[*] Blockheader: {}'.format(blockheader))
			print(Fore.YELLOW , '[*] Blockheader: {}'.format(blockheader))
			payload = bytes('{"params": ["'+address+'","'+ctx.job_id+'","'+ctx.extranonce2+'","'+ctx.ntime+'","'+nonce+'"],"id":1,"method":"mining.submit"}\n','utf-8')
			logg('[*] Payload:{}'.format(payload))
			print(Fore.MAGENTA, '[' , timer() , ']' , Fore.BLUE , '[*] Payload:' , Fore.GREEN , ' {}'.format(payload))
			sock.sendall(payload)
			ret = sock.recv(1024)
			logg('[*] Pool response: {}'.format(ret))
			print(Fore.MAGENTA, '[', timer(), ']', Fore.GREEN, '[*] Pool Response:', Fore.CYAN, '{}'.format(ret))
			return True


def block_listener(t):
	lines = sock.recv(1024).decode().split('\n')
	response = json.loads(lines[0])
	print(response)
	ctx.sub_details, ctx.extranonce1, ctx.extranonce2_size = response['result']
	print(ctx.sub_details, ctx.extranonce1, ctx.extranonce2_size)
	sock.sendall(b'{"params": ["' + address.encode() + b'", "password"], "id": 2, "method": "mining.authorize"}\n')
	response = b''
	while response.count(b'\n') < 4 and not (b'mining.notify' in response):
		response += sock.recv(1024)
		print(response)
	responses = [json.loads(res) for res in response.decode().split('\n') if len(res.strip()) > 0 and 'mining.notify' in res]
	print(responses)
	ctx.job_id , ctx.prevhash , ctx.coinb1 , ctx.coinb2 , ctx.merkle_branch , ctx.version , ctx.nbits , ctx.ntime , ctx.clean_jobs = responses[0]['params']
	ctx.updatedPrevHash = ctx.prevhash
	while True:
		t.check_self_shutdown()
		if t.exit:
			break
		response = b''
		while response.count(b'\n') < 4 and not (b'mining.notify' in response) : response += sock.recv(1024)
		responses = [json.loads(res) for res in response.decode().split('\n') if len(res.strip()) > 0 and 'mining.notify' in res]
		if responses[0]['params'][1] != ctx.prevhash:
			ctx.job_id , ctx.prevhash , ctx.coinb1 , ctx.coinb2 , ctx.merkle_branch , ctx.version , ctx.nbits , ctx.ntime , ctx.clean_jobs = responses[0]['params']



sock.sendall(b'{"id": 1, "method": "mining.subscribe", "params": []}\n')


{'result': [[['mining.notify', '693da59c']], '1a5a3d69', 8], 'id': 1, 'error': None}
[['mining.notify', '693da59c']] 1a5a3d69 8
b'{"result":false,"error":"Empty workername parameter","id":2}\n'

sock.sendall(b'{"params": ["' + address.encode() + b'", "password"], "id": 2, "method": "mining.authorize"}\n')





*/
