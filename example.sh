#!/bin/sh

wsm="./normalize-txt.wasm"

input1(){
	seq 0xa1 0xbf |
		xargs printf 'efbd%02x\n' |
		xxd -r -ps
}

input2(){
	seq 0x80 0x9d |
		xargs printf 'efbe%02x\n' |
		xxd -r -ps
}

echo original
input1
echo

echo normalized
input1 | wasmtime run "${wsm}"
echo

echo original
input2
echo

echo normalized
input2 | wasmtime run "${wsm}"
echo
