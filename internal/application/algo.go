package application

import (
	"time"

	"github.com/marcelomatz/matz-core/telemetry"
)

// SystemClock usa o relogio real.
type SystemClock struct{}

// NowMs devolve o tempo atual em milissegundos.
func (SystemClock) NowMs() int64 { return time.Now().UnixMilli() }

// ShannonPerChar calcula a entropia de Shannon por caractere (bits) usando o COE Framework.
func ShannonPerChar(token string) float64 {
	counts := make(map[rune]int, len(token))
	for _, r := range token {
		counts[r]++
	}
	bits, _ := telemetry.ShannonEntropy(counts)
	return bits
}
