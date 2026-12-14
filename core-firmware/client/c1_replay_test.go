package main

import (
	"encoding/binary"
	"math"
	"math/rand"
	"testing"
)

// Replay 48k stereo -> 16k mono through the real mic DSP, with repeatable attenuation.
func TestC1PlaybackSweep(t *testing.T) {
	le := binary.LittleEndian
	for _, kind := range []string{"voice", "rain", "fan", "echo"} {
		for _, db := range []int{24, 28, 32, 36, 38, 40, 44} {
			var first [2]int
			for mode := 0; mode < 2; mode++ {
				rng := rand.New(rand.NewSource(17))
				dc := DCBlocker{gain: 2.5}
				noise, floor := 70., 45.
				streak := 0
				in, out := make([]byte, 1920), make([]byte, 1920)
				for i := 0; i < 80; i++ {
					for j := 0; j < 960; j++ {
						n := 960*i + j
						v := rng.NormFloat64() * 8
						switch kind {
						case "voice", "echo":
							off := (n - 9600) * 12
							if kind == "echo" {
								off = n * 12
							}
							if off >= 0 && off+12 <= len(btVoiceActivePCM) {
								sum := 0.
								for k := 0; k < 12; k += 2 {
									sum += float64(int16(le.Uint16(btVoiceActivePCM[off+k:])))
								}
								gain := math.Pow(10, -float64(db)/20.)
								if kind == "echo" {
									gain *= math.Exp(-float64(n) / 1250)
								}
								v += gain * sum / 6
							}
						case "fan":
							v += float64(db) * 12 * math.Sin(2*math.Pi*95*float64(n)/16000)
						case "rain":
							v += rng.NormFloat64() * float64(db) * 8
						}
						le.PutUint16(in[j*2:], uint16(int16(math.Round(v))))
					}
					fm := dc.Process(in, out)
					var hit bool
					if mode == 0 {
						d := classifyVADFrame(fm, floor)
						updateAmbientFloors(&noise, &floor, fm, !d.isVoicedSpeech || d.isBroadbandNoise)
						if i >= 5 && d.isVoicedSpeech {
							streak++
						} else {
							streak = 0
						}
						hit = streak >= 4
					} else {
						hit, _ = stepFollowUpVAD(&streak, &noise, &floor, fm, int64(i*60))
					}
					if hit {
						first[mode] = (i + 1) * 60
						break
					}
				}
			}
			if kind == "voice" {
				t.Logf("attenuation %d dB | old/new trigger ms %v (0=miss)", db, first)
				if (db == 36 || db == 38) && (first[1] == 0 || first[1] > 900) {
					t.Error("missed early soft speech")
				}
				if first[0] > 0 && first[1] == 0 {
					t.Error("regression")
				}
			} else if first[1] != 0 {
				t.Errorf("false trigger %s %d %v", kind, db, first)
			}
		}
	}
}
