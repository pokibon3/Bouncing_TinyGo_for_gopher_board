# Bouncing_LED for Tiny Go

## ハードウェア
マイコンボードは、sat0ken氏のgopher-board（RP2040-Zero搭載）を使用します。  
Grove端子の3番ピン（D2）に144発のNeoPixelのDinを接続します。  

![](img/2025-09-26-13-12-41.png)

## gopher-board-workshop
https://github.com/sat0ken/gopher-board-workshop?tab=readme-ov-file

## TinyGoのインストールと実行
以下を参考にWindows TinyGoの環境を構築してください。  
https://tinygo.org/getting-started/install/windows/

~~~
scoop install go
scoop install tinygo
tinygo version
tinygo version 0.39.0 windows/amd64 (using go version go1.25.0 and LLVM version 19.1.2)
scoop update tinygo
scoop install binaryen
scoop update binaryen
scoop install avrdude
scoop update avrdude

go get tinygo.org/x/drivers
tinygo flash --target waveshare-rp2040-zero --size short ./main.go
~~~

## Bouncing-LED by KenKenMkIISR
アルゴリズムはKenKenMkIISR氏の跳ねるLEDアニメーションを参考にしています。
https://github.com/KenKenMkIISR/Bouncing-LED


## gopher-board-workshop
gopher-boardの詳細については、sat0ken氏のGitHubを参照してください。   

https://github.com/sat0ken/gopher-board-workshop?tab=readme-ov-file
