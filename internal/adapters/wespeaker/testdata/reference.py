"""Regenerates the references the Go tests compare against.

    uv run --with kaldi-native-fbank --with sherpa-onnx --with numpy python testdata/reference.py MODEL.onnx
"""
import json, math, sys
import numpy as np, kaldi_native_fbank as knf

samples = [int(round(8000 * math.sin(2 * math.pi * 440 * n / 16000) + 3000 * math.sin(2 * math.pi * 1234 * n / 16000) + 500 * math.sin(n * 0.37) * math.cos(n * 0.011))) for n in range(20800)]
x = (np.array(samples, dtype=np.float32) / 32768).tolist()

o = knf.FbankOptions()
o.frame_opts.dither = 0
o.frame_opts.snip_edges = False
o.frame_opts.samp_freq = 16000
o.mel_opts.num_bins = 80
o.mel_opts.low_freq = 20
o.mel_opts.high_freq = -400
f = knf.OnlineFbank(o)
f.accept_waveform(16000, [v * 32768 for v in x])
f.input_finished()
frames = [f.get_frame(i).tolist() for i in range(f.num_frames_ready)]
out = {"frames": len(frames), "first": frames[0], "middle": frames[len(frames) // 2], "last": frames[-1]}

if len(sys.argv) > 1:
    import sherpa_onnx
    ext = sherpa_onnx.SpeakerEmbeddingExtractor(sherpa_onnx.SpeakerEmbeddingExtractorConfig(model=sys.argv[1], num_threads=1))
    s = ext.create_stream()
    s.accept_waveform(sample_rate=16000, waveform=x)
    s.input_finished()
    out["embedding"] = ext.compute(s)

json.dump(out, open("testdata/reference.json", "w"))
