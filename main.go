package main

import (
		"image/color"
    "machine"
    "time"

    "tinygo.org/x/drivers/ws2812"
)

// ===== ポート設定・定数 =====
const (
    LEDNum  = 144 // LEDの総数
    Block   = 8   // LEDブロック長
    Bright  = 60  // 明るさ(0..255相当)
    Gravity = 20  // 重力加速度(固定小数点で使用)

    // 最下点での跳ね返り係数 = R1/R2
    R1      = 3
    R2      = 5
    RefMinV = -80 // 跳ね返り最小速度

    // 反転表示したい場合 true
    Reverse = false
)

// Waveshare RP2040 Zero のオンボードNeoPixelは多くのロットで GPIO16。
// 配線に合わせて変更すること。
var dataPin = machine.D2  // machine.D16
var	eyesPin  = machine.D29

// LED色配列: 0(消灯), 1(赤)～8(緑)～16(青)～24(赤)
var leds [LEDNum]uint8
var	eyes [2]color.RGBA

// 送信用バッファ(各LED: GRB の3バイト)
var buf = make([]byte, LEDNum*3)

func setBlock(y uint16, c uint8) {
    // y位置から上向きにBlock個のLEDを同色で塗る
    for i := uint8(0); i < Block; i++ {
        leds[y] = c
        if y == 0 {
            break
        }
        y--
    }
}

func ledShow(w ws2812.Device) {
    // leds配列(色コード)→buf(GRB)へ変換して出力
    for i := 0; i < LEDNum; i++ {
        var c uint8
        if Reverse {
            c = leds[LEDNum-1-i]
        } else {
            c = leds[i]
        }

        r, g, b := colorFromCode(c)

        // ws2812はGRB順
        off := i * 3
        buf[off+0] = g
        buf[off+1] = r
        buf[off+2] = b
    }
    _, _ = w.Write(buf)
}

func colorFromCode(c uint8) (r, g, b uint8) {
    if c == 0 {
        return 0, 0, 0
    }
    // Brightは最大255相当。元コードは >>3 で 8段階に正規化。
    // ここでも同じ比率で整数演算。
    // 1..8:   R = c,         G = 8-c,  B = 0
    // 9..16:  R = 16-c,      G = 0,    B = c-8
    // 17..24: R = 0,         G = c-16, B = 24-c
    // 各成分は 0..8 を Bright でスケール
    scale := func(v int) uint8 {
        if v <= 0 {
            return 0
        }
        // (v * Bright) >> 3  と等価（vは0..8）
        return uint8((v * Bright) >> 3)
    }

    if c <= 8 {
        r = scale(int(c))
        g = scale(int(8 - c))
        b = 0
    } else if c <= 16 {
        r = scale(int(16 - c))
        g = 0
        b = scale(int(c - 8))
    } else if c <= 24 {
        r = 0
        g = scale(int(c - 16))
        b = scale(int(24 - c))
    } else {
        r, g, b = 0, 0, 0
    }
    return
}

func main() {
	colors := []color.RGBA{
		{R: 64, G: 0, B: 0},   // 赤
		{R: 0, G: 64, B: 0},   // 緑
		{R: 0, G: 0, B: 64},   // 青
		{R: 64, G: 64, B: 0}, // 黄色
		{R: 0, G: 64, B: 64}, // シアン
		{R: 64, G: 0, B: 64}, // マゼンタ
	}
	offset := 0 // 色のオフセットを管理
    // WS2812初期化
    dataPin.Configure(machine.PinConfig{Mode: machine.PinOutput})
	eyesPin.Configure(machine.PinConfig{Mode: machine.PinOutput})
	weyes := ws2812.NewWS2812(eyesPin)
    w     := ws2812.New(dataPin)

    // 最初は全消灯
    for i := range leds {
        leds[i] = 0
    }
    ledShow(w)
    time.Sleep(5 * time.Millisecond)

    // 落下中のLEDブロックの色
    col := uint8(1)

    for {
        // ====== 跳ねるLED群の構築 ======
        var y int32                  // 先頭位置(0が一番上)
        var v int32                  // 落下速度
        h := int32(LEDNum << 8)      // 最下点位置(固定小数点8bit)

        for {
            // ブロック1本を上から落として、最下点に達したら固定して積む
            y = 0
            v = 0
            for y < h {
                setBlock(uint16(y>>8), col)
                ledShow(w)
                time.Sleep(10 * time.Millisecond)
                setBlock(uint16(y>>8), 0)

                v = v + Gravity // 速度
                y = y + v       // 位置

                if y >= h { // 最下点に衝突
                    y = h - 256
                    v = -v * R1 / R2
                    if v > RefMinV {
                        // 最下点のすぐ上に固定表示
                        setBlock(uint16(h>>8)-1, col)
                        ledShow(w)
                        // 1ブロック分 最下点を上げる
                        h -= int32(Block * 256)
                        // 色回し(元コード: (col+18)%24+1)
                        col = (col + 18) % 24
                        if col == 0 {
                            col = 1
                        }
                    }
                }
            }
			for i := range eyes {
				// 各LEDに対してオフセットを適用して色を設定
				eyes[i] = colors[(i+offset)%len(colors)]
			}
			weyes.WriteColors(eyes[:]) // LEDストリップに色を送信
			offset = (offset + 1) % len(colors) // オフセットをシフト
            if h < 256 {
                break // もう積む場所がない
            }
        }

        ledShow(w)
        time.Sleep(500 * time.Millisecond)

        // ====== 接続されたLED全体の落下 ======
        y = 0 // 最後尾の位置
        v = 0 // 落下速度
        limit := int32(LEDNum << 8)
        for y < limit {
            y += v
            v += Gravity / 2 // 摩擦考慮でやや弱め

            // 下から上へ詰め直す
            for i := LEDNum - 1; i >= int(y>>8); i-- {
                y1 := (int32(i) << 8) + (y & 0xFF) - v
                if y1 >= y {
                    leds[i] = leds[int(y1>>8)]
                } else {
                    leds[i] = 0
                }
            }

            ledShow(w)
            time.Sleep(10 * time.Millisecond)
        }
        time.Sleep(500 * time.Millisecond)
    }
}
