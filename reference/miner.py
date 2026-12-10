import binascii
import hashlib
import json
import logging
import random
import socket
import threading
import time
import traceback
import requests
from datetime import datetime
from signal import SIGINT , signal
from colorama import Back , Fore , Style
import contextvars as ctx
# import context as ctx

job_id = None
nbits = None
coinb1 = None
coinb2 = None
extranonce1 = None
extranonce2 = None
nHeightDiff = None
prevHash = None
updatePrevHash = None
version = None
ntime = None
clean_jobs = None
# merkle_root = None
merkle_branch = None
extranonce2_size = None


sock = None

def timer():
	tcx = datetime.now().time()
	return tcx

pool = ('solo.ckpool.org' , 3333)
server = ("127.0.0.1", 5656)
address = 'bc1qn9cyt4w4c3u4c6thm37qdmw8z2ashtgxteakqp'

# print(Back.BLUE , Fore.WHITE , 'WALLET:' , Fore.BLACK , str(address) , Style.RESET_ALL)

def handler(signal_received , frame):
	ctx.fShutdown = True
	print(Fore.MAGENTA , '[' , timer() , ']' , Fore.YELLOW , 'Terminating Miner, Please Wait..')
	quit()

def logg(msg):
	logging.basicConfig(level = logging.INFO , filename = "miner.log", format = '%(asctime)s %(message)s')  # include timestamp
	logging.info(msg)

def get_current_block_height():
	# returns the current network height
	r = requests.get('https://blockchain.info/latestblock')
	return int(r.json()['height'])

def rand_int():
	return hex(random.randint(0 , 2 ** 32 - 1))

def bitcoin_miner(t , restarted = False):
	global nHeightDiff

	target = (nbits[2:] + '00' * (int(nbits[:2], 16) - 3)).zfill(64)
	randInt = random.randint(0, 2**32-1)
	extranonce2 = hex(randInt)[2:].zfill(2 * extranonce2_size)

	print("nbits: {0}: {1}".format(nbits, nbits[2:]))

	# 1701f0a3
	# 20 
	print("{0}".format(nbits))
	f = int(nbits[:2], 16) - 3
	print("{0} ".format(f))

	# nbits 1701f0a3
	# Target: 00000000000000000001f0a30000000000000000000000000000000000000000 | 
	# Extranonce2: 00000000045ffda8 |
	# 			   00000000ebdb2d06 
	#   		   0000000057ec110a
	# Coinbase: 01000000010000000000000000000000000000000000000000000000000000000000000000ffffffff3703ecf00e000443f9166b04d6ac99030ccac2656c00000000045ffda80a636b706f6f6c1375772f736f6c6f2e636b706f6f6c2e6f72672ffffffffe030763b41200000000160014997045d5d5c4795c6977dc7c06edc712bb0bad06e0b861000000000016001451ed61d2f6aa260cc72cdf743e4e436a82c010270000000000000000266a24aa21a9ed1ed3fb71a9c53c12f6df0435e90995101dd520e84ec862b8a53b91f1231d668eebf00e00 | 
	# Merkle: 4e98b94eb87e426bb868e212e2f4742d4099771f36e1a14c562db3b8fac070b7 | 
	# Nonce: 7aa56eff | 
	# Blockheader: 20000000423e8aa71df6c073ac3d1d407d6ca8a6fb5d73c0000083e500000000000000004e98b94eb87e426bb868e212e2f4742d4099771f36e1a14c562db3b8fac070b76b16f9431701f0a37aa56eff000000800000000000000000000000000000000000000000000000000000000000000000000000000000000080020000

	print(extranonce2)
	coinbase = coinb1 + extranonce1 + extranonce2 + coinb2
	coinbasehex = binascii.unhexlify(coinbase)
	print("coinbase: {0} || hex: {1}".format(coinbase, coinbasehex))
	
	coinbase_hash_bin = hashlib.sha256(hashlib.sha256(binascii.unhexlify(coinbase)).digest()).digest()
	
	cbhexhash = binascii.hexlify(coinbase_hash_bin).decode()
	
	merkle_root = coinbase_hash_bin
	print("coinbase: {0} | cbhash: {1}".format(coinbase, cbhexhash))
	for h in merkle_branch:
		print("h: {0} | root: {1}".format(h, merkle_root))
		print("{0}".format( binascii.unhexlify(h)))
		merkle_root = hashlib.sha256(hashlib.sha256(merkle_root + binascii.unhexlify(h)).digest()).digest()
	merkle_root = binascii.hexlify(merkle_root).decode()
	merkle_root = ''.join([merkle_root[i] + merkle_root[i + 1] for i in range(0 , len(merkle_root) , 2)][: :-1])
	work_on = get_current_block_height()

	nonce = rand_int()[2:].zfill(8)
	blockheader = version + prevHash + merkle_root + ntime + nbits + nonce + '000000800000000000000000000000000000000000000000000000000000000000000000000000000000000080020000'

	# print("Target: {0} | Extranonce2: {1} | Coinbase: {2} | Merkle: {3} | Nonce: {4} | Blockheader: {5}".format(target, extranonce2, coinbase, merkle_root, nonce, blockheader))

	# nHeightDiff[work_on + 1] = 0
	#000000000000000000013f3344a94d3383c4b97f92d51dd283514a58a035b21f
	_diff = int("0000000000000000000FFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF" , 16)
	
	logg('[*] Working to solve block with height {}'.format(work_on + 1))
	print(Fore.MAGENTA, '[', timer(), ']', Fore.YELLOW, '[*] Working to solve block with ', Fore.RED, 'height {}'.format(work_on + 1))
	while True:
		# t.check_self_shutdown()
		# if t.exit:
		# 	break
		# if ctx.prevhash != ctx.updatedPrevHash:
		# 	logg('[*] New block {} detected on network '.format(ctx.prevhash))
		# 	print(Fore.YELLOW, '[', timer(), ']', Fore.MAGENTA, '[*] New block {} detected on', Fore.BLUE, ' network '.format(ctx.prevhash))
		# 	logg('[*] Best difficulty will trying to solve block {} was {}'.format(work_on + 1 , nHeightDiff[work_on + 1]))
		# 	print(Fore.MAGENTA, '[', timer(), ']', Fore.GREEN, '[*] Best difficulty will trying to solve block', Fore.WHITE, '{}', Fore.BLUE, 'was {}'.format(work_on + 1, ctx.nHeightDiff[work_on + 1]))
		# 	ctx.updatedPrevHash = ctx.prevhash
		# 	bitcoin_miner(t , restarted = True)
		# 	print(Back.YELLOW , Fore.MAGENTA , '[' , timer() , ']' , Fore.BLUE , 'Bitcoin Miner Restart Now...' , Style.RESET_ALL)
		# 	continue
		nonce_0 = rand_int()
		nonce =  nonce_0[2:].zfill(8)  # nNonce   #hex(int(nonce,16)+1)[2:]
		# Nonce: 870369ba | Partial 0x870369ba
		# print("Nonce: {0} | Partial {1}".format(nonce, nonce_0))
		blockheader = version + prevHash + merkle_root + ntime + nbits + nonce + '000000800000000000000000000000000000000000000000000000000000000000000000000000000000000080020000'
		# print("Blockheader: {0} | Unhex: {1}".format(blockheader, binascii.unhexlify(blockheader)))
		# print(blockheader)
		# send_data(blockheader)
		hash = hashlib.sha256(hashlib.sha256(binascii.unhexlify(blockheader)).digest()).digest()
		
		hash = binascii.hexlify(hash).decode()
		# print("Hash:", hash)
		# if hash.startswith('0000000000000000000'):
		if hash.startswith('00000000'):
			logg('[*] New hash: {} for block {}'.format(hash , work_on + 1))
			# print(Fore.MAGENTA, '[', timer() , ']', Fore.YELLOW, '[*] New hash:', Fore.WHITE, '{} for block', Fore.WHITE, {}'.format(hash , work_on + 1)
			print(Fore.MAGENTA, '[', timer(), ']', Fore.BLUE, 'Hash:', str(hash))
		this_hash = int(hash , 16)
		difficulty = _diff / this_hash
		# if nHeightDiff[work_on + 1] < difficulty:
			# nHeightDiff[work_on + 1] = difficulty
		if hash < target:
			logg('[*] Block {} solved.'.format(work_on + 1))
			print(Fore.MAGENTA , '[' , timer() , ']' , Fore.YELLOW , '[*] Block {} solved.'.format(work_on + 1))
			logg('[*] Block hash: {}'.format(hash))
			print(Fore.YELLOW)
			print(Fore.MAGENTA , '[' , timer() , ']' , Fore.YELLOW , '[*] Block hash: {}'.format(hash))
			logg('[*] Blockheader: {}'.format(blockheader))
			print(Fore.YELLOW , '[*] Blockheader: {}'.format(blockheader))
			payload = bytes('{"params": ["'+address+'","'+job_id+'","'+extranonce2+'","'+ntime+'","'+nonce+'"],"id":1,"method":"mining.submit"}\n','utf-8')
			logg('[*] Payload:{}'.format(payload))
			print(Fore.MAGENTA, '[' , timer() , ']' , Fore.BLUE , '[*] Payload:' , Fore.GREEN , ' {}'.format(payload))
			sock.sendall(payload)
			ret = sock.recv(1024)
			logg('[*] Pool response: {}'.format(ret))
			print(Fore.MAGENTA, '[', timer(), ']', Fore.GREEN, '[*] Pool Response:', Fore.CYAN, '{}'.format(ret))
			return True

def block_listener(t):
	global extranonce1, extranonce2_size
	global job_id, prevHash, coinb1, coinb2, merkle_branch, version, nbits, ntime, clean_jobs
	sock = socket.socket(socket.AF_INET , socket.SOCK_STREAM)
	sock.connect(pool)
	# 
	sock.sendall(b'{"id": 1, "method": "mining.subscribe", "params": []}\n')
	lines = sock.recv(1024).decode().split('\n')
	response = json.loads(lines[0])
	# print(response)
	# ctx.sub_details, extranonce1, ctx.extranonce2_size = response['result']
	extranonce1 = response['result'][1]
	extranonce2_size = response['result'][2]
	# print("Extranonce1:", extranonce1)
	# 
	sock.sendall(b'{"params": ["' + address.encode() + b'", "password"], "id": 2, "method": "mining.authorize"}\n')
	response = b''
	while response.count(b'\n') < 4 and not (b'mining.notify' in response):
		response += sock.recv(1024)
		# print("Response: ", response)
	responses = [json.loads(res) for res in response.decode().split('\n') if len(res.strip()) > 0 and 'mining.notify' in res]
	# print("Responses: ", responses)
	# print("Responses:[0]", responses[0])
	# print("Responses:[0]param", responses[0]["params"])
	job_id = responses[0]["params"][0]
	prevHash = responses[0]["params"][1]
	coinb1 = responses[0]["params"][2]
	coinb2 = responses[0]["params"][3]
	merkle_branch = responses[0]["params"][4]
	version = responses[0]["params"][5]
	nbits = responses[0]["params"][6]
	ntime = responses[0]["params"][7]
	clean_jobs = responses[0]["params"][8]
	# ctx.job_id , ctx.prevhash , ctx.coinb1 , ctx.coinb2 , ctx.merkle_branch , ctx.version , ctx.nbits , ctx.ntime , ctx.clean_jobs = responses[0]['params']
	# ctx.updatedPrevHash = ctx.prevhash
	
	# print("Job:", job_id)
	# print("prev:", prevHash)
	# print("coin1:", coinb1)
	# print("coin2:", coinb2)
	# print("merkle:", merkle_branch)
	# print("ver:", version)
	# print("n:", nbits)
	# print("n:", ntime)
	
	# while True:
	# 	# t.check_self_shutdown()
	# 	# if t.exit:
	# 	# 	break
	# 	response = b''
	# 	while response.count(b'\n') < 4 and not (b'mining.notify' in response) : response += sock.recv(1024)
	# 	responses = [json.loads(res) for res in response.decode().split('\n') if len(res.strip()) > 0 and 'mining.notify' in res]
	# 	if responses[0]['params'][1] != ctx.prevhash:
	# 		ctx.job_id , ctx.prevhash , ctx.coinb1 , ctx.coinb2 , ctx.merkle_branch , ctx.version , ctx.nbits , ctx.ntime , ctx.clean_jobs = responses[0]['params']

def StartMining():
	subscribe_t = NewSubscribeThread(None)
	subscribe_t.start()
	logg("[*] Subscribe thread started.")
	print(Fore.MAGENTA , "[" , timer() , "]" , Fore.GREEN , "[*] Subscribe thread started.")
	time.sleep(4)
	# miner_t = CoinMinerThread(None)
	# miner_t.start()
	bitcoin_miner(None, False)
	logg("[*] Bitcoin Miner Thread Started")
	print(Fore.MAGENTA, "[", timer(), "]", Fore.GREEN, "[*] BTC Miner Thread Started")
	while True:
		time.sleep(4)
	print(Fore.BLUE, '--------------~~(' , Fore.YELLOW , '' , Fore.BLUE , ' )~~--------------')

def check_for_shutdown(t):
	n = t.n
	return
	if ctx.fShutdown:
		if n != -1 :
			ctx.listfThreadRunning[n] = False
			t.exit = True

def double(data):
	# return (hashlib.sha256(hashlib.sha256(data.encode("ascii")).digest()).digest())
	return binascii.hexlify(hashlib.sha256(hashlib.sha256(data).digest()).digest()).decode()

def hexl(data):
	return binascii.hexlify(data)

def unhex(data):
	return binascii.unhexlify(data)

def send_data(d):
	sock = socket.socket(socket.AF_INET , socket.SOCK_STREAM)
	sock.connect(server)
	sock.sendall(d)

class ExitedThread(threading.Thread):
	def __init__(self , arg , n) :
		super(ExitedThread , self).__init__()
		self.exit = False
		self.arg = arg
		self.n = n

	def run(self):
		self.thread_handler(self.arg , self.n)
		pass

	def thread_handler(self , arg , n):
		return
		while True:
			check_for_shutdown(self)
			if self.exit:
				break
			ctx.listfThreadRunning[n] = True
			try:
				self.thread_handler2(arg)
			except Exception as e:
				logg("ThreadHandler()")
				print(Fore.MAGENTA , '[' , timer() , ']' , Fore.WHITE , 'ThreadHandler()')
				logg(e)
				print(Fore.RED , e)
			ctx.listfThreadRunning[n] = False
			time.sleep(2)
			pass

	def thread_handler2(self , arg):
		raise NotImplementedError("must impl this func")

	def check_self_shutdown(self):
		check_for_shutdown(self)

	def try_exit(self):
		self.exit = True
		ctx.listfThreadRunning[self.n] = False
		pass

class CoinMinerThread(ExitedThread):
	def __init__(self , arg = None):
		super(CoinMinerThread , self).__init__(arg , n = 0)

	def thread_handler2(self , arg):
		self.thread_bitcoin_miner(arg)

	def thread_bitcoin_miner(self , arg):
		ctx.listfThreadRunning[self.n] = True
		check_for_shutdown(self)
		try:
			ret = bitcoin_miner(self)
			logg(Fore.MAGENTA , "[" , timer() , "] [*] Miner returned %s\n\n" % "true" if ret else "false")
			print(Fore.LIGHTCYAN_EX , "[*] Miner returned %s\n\n" % "true" if ret else "false")
		except Exception as e:
			logg("[*] Miner()")
			print(Back.WHITE , Fore.MAGENTA , "[" , timer() , "]" , Fore.BLUE , "[*] Miner()")
			logg(e)
			traceback.print_exc()
		ctx.listfThreadRunning[self.n] = False

class NewSubscribeThread(ExitedThread):
	def __init__(self , arg = None):
		super(NewSubscribeThread , self).__init__(arg , n = 1)

	def thread_handler2(self , arg):
		self.thread_new_block(arg)

	def thread_new_block(self , arg):
		ctx.listfThreadRunning[self.n] = True
		check_for_shutdown(self)
		try:
			ret = block_listener(self)
		except Exception as e:
			logg("[*] Subscribe thread()")
			print(Fore.MAGENTA , "[" , timer() , "]" , Fore.YELLOW , "[*] Subscribe thread()")
			logg(e)
			traceback.print_exc()
		ctx.listfThreadRunning[self.n] = False

if __name__ == '__main__':
	signal(SIGINT , handler)
	print(double(b"123"))
	block_listener(None)
	StartMining()
