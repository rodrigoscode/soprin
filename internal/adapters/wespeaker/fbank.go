package wespeaker

import (
	"math"
	"math/cmplx"
)

const (
	sampleRate  = 16000
	frameLength = 400
	frameShift  = 160
	fftSize     = 512
	melBins     = 80
	lowFreq     = 20.0
	highFreq    = sampleRate/2 - 400.0
	preemphasis = 0.97
)

var (
	poveyWindow = func() []float64 {
		w := make([]float64, frameLength)
		for i := range w {
			w[i] = math.Pow(0.5-0.5*math.Cos(2*math.Pi*float64(i)/float64(frameLength-1)), 0.85)
		}
		return w
	}()
	melFilters = func() [][]float64 {
		mel := func(f float64) float64 { return 1127 * math.Log(1+f/700) }
		lo, hi := mel(lowFreq), mel(highFreq)
		delta := (hi - lo) / (melBins + 1)
		banks := make([][]float64, melBins)
		for b := range banks {
			left, center, right := lo+float64(b)*delta, lo+float64(b+1)*delta, lo+float64(b+2)*delta
			banks[b] = make([]float64, fftSize/2)
			for i := range banks[b] {
				m := mel(float64(i) * sampleRate / fftSize)
				switch {
				case m > left && m <= center:
					banks[b][i] = (m - left) / (center - left)
				case m > center && m < right:
					banks[b][i] = (right - m) / (right - center)
				}
			}
		}
		return banks
	}()
)

// WHY: the model metadata says feature_normalize_type global-mean: the mean of every bin over the stretch is removed before the model sees it.
func features(samples []int16) [][]float32 {
	out := logMel(samples)
	for b := range melBins {
		var mean float64
		for _, row := range out {
			mean += float64(row[b])
		}
		mean /= float64(len(out))
		for _, row := range out {
			row[b] -= float32(mean)
		}
	}
	return out
}

// WHY: sherpa-onnx feeds its speaker models kaldi-native-fbank frames with no dither, centred on each shift (snip_edges false) and a Povey window; the model only works on those.
func logMel(samples []int16) [][]float32 {
	n := len(samples)
	frames := (n + frameShift/2) / frameShift
	if n == 0 || frames == 0 {
		return nil
	}
	out := make([][]float32, frames)
	win := make([]float64, frameLength)
	spec := make([]complex128, fftSize)
	for f := range out {
		start := f*frameShift + frameShift/2 - frameLength/2
		var mean float64
		for i := range win {
			win[i] = float64(samples[reflect(start+i, n)])
			mean += win[i]
		}
		mean /= frameLength
		for i := range win {
			win[i] -= mean
		}
		for i := frameLength - 1; i > 0; i-- {
			win[i] -= preemphasis * win[i-1]
		}
		win[0] -= preemphasis * win[0]
		for i := range spec {
			spec[i] = 0
			if i < frameLength {
				spec[i] = complex(win[i]*poveyWindow[i], 0)
			}
		}
		fft(spec)
		row := make([]float32, melBins)
		for b, bank := range melFilters {
			var e float64
			for i, w := range bank {
				if w != 0 {
					a := cmplx.Abs(spec[i])
					e += w * a * a
				}
			}
			row[b] = float32(math.Log(max(e, float32Epsilon)))
		}
		out[f] = row
	}
	return out
}

const float32Epsilon = 1.1920928955078125e-07

func reflect(i, n int) int {
	for i < 0 || i >= n {
		if i < 0 {
			i = -i - 1
		} else {
			i = 2*n - 1 - i
		}
	}
	return i
}

func fft(a []complex128) {
	n := len(a)
	for i, j := 1, 0; i < n; i++ {
		bit := n >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		j ^= bit
		if i < j {
			a[i], a[j] = a[j], a[i]
		}
	}
	for size := 2; size <= n; size <<= 1 {
		step := cmplx.Exp(complex(0, -2*math.Pi/float64(size)))
		for start := 0; start < n; start += size {
			w := complex(1, 0)
			for k := range size / 2 {
				u, v := a[start+k], a[start+k+size/2]*w
				a[start+k], a[start+k+size/2] = u+v, u-v
				w *= step
			}
		}
	}
}
