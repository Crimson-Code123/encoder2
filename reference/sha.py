import binascii
import hashlib

def main():
    g = double("123".encode("utf-8"))
    f = binascii.hexlify(g).decode()
    print(f)


def double(data):
    return hashlib.sha256(hashlib.sha256(data).digest()).digest()

if __name__ == "__main__":
    main()
