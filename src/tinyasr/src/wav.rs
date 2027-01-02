//! Reads a WAV of 16 kHz, mono, 16 bit, a part at a time.

use std::io::Read;

pub struct Wav<R> {
    samples: std::io::Take<R>,
}

impl<R: Read> Wav<R> {
    pub fn new(mut from: R) -> Result<Wav<R>, String> {
        let broken = |_| "the recording is not a whole WAV file".to_string();
        let mut head = [0; 12];
        from.read_exact(&mut head).map_err(broken)?;
        if &head[..4] != b"RIFF" || &head[8..] != b"WAVE" {
            return Err(format!("the recording is not a WAV file; {ADVICE}"));
        }
        let mut fits = false;
        loop {
            let mut chunk = [0; 8];
            from.read_exact(&mut chunk).map_err(broken)?;
            let size = u32::from_le_bytes([chunk[4], chunk[5], chunk[6], chunk[7]]);
            if &chunk[..4] == b"data" {
                if !fits {
                    return Err("the recording does not say its format before its data".into());
                }
                return Ok(Wav { samples: from.take(size.into()) });
            }
            let mut body = Vec::new();
            from.by_ref().take(u64::from(size) + u64::from(size % 2)).read_to_end(&mut body).map_err(broken)?;
            if &chunk[..4] == b"fmt " && body.len() >= 16 {
                let short = |at: usize| u16::from_le_bytes([body[at], body[at + 1]]);
                let rate = u32::from_le_bytes([body[4], body[5], body[6], body[7]]);
                // 0xFFFE has the real kind further on; with 16 bit it is whole numbers.
                if !matches!(short(0), 1 | 0xFFFE) || short(2) != 1 || rate != 16000 || short(14) != 16 {
                    return Err(format!("the recording has {rate} Hz, {} channel(s), {} bit; {ADVICE}", short(2), short(14)));
                }
                fits = true;
            }
        }
    }

    /// The next samples, up to so many seconds; none at the end.
    pub fn read(&mut self, seconds: usize) -> Result<Vec<f32>, String> {
        let mut bytes = Vec::new();
        self.samples.by_ref().take(2 * 16000 * seconds as u64).read_to_end(&mut bytes).map_err(|e| format!("the recording cannot be read: {e}"))?;
        Ok(bytes.as_chunks().0.iter().map(|&b| f32::from(i16::from_le_bytes(b)) / 32768.0).collect())
    }
}

const ADVICE: &str = "give a WAV of 16000 Hz, mono, 16 bit: ffmpeg -i <recording> -ar 16000 -ac 1 -c:a pcm_s16le note.wav";

#[cfg(test)]
mod tests {
    use super::Wav;

    fn file(rate: u32, channels: u16, extra: &[u8], samples: &[i16]) -> Vec<u8> {
        let mut f = b"RIFF\0\0\0\0WAVE".to_vec();
        f.extend(extra);
        f.extend(b"fmt \x10\0\0\0\x01\0");
        f.extend(channels.to_le_bytes());
        f.extend(rate.to_le_bytes());
        f.extend([0, 0, 0, 0, 2, 0, 16, 0]);
        f.extend(b"data");
        f.extend((2 * samples.len() as u32).to_le_bytes());
        f.extend(samples.iter().flat_map(|s| s.to_le_bytes()));
        f
    }

    #[test]
    fn reads_samples_past_other_chunks() {
        let mut f = file(16000, 1, b"LIST\x03\0\0\0abc\0", &[0, 16384, -32768]);
        f.extend(b"more"); // belongs to no sample
        let mut wav = Wav::new(&f[..]).unwrap();
        assert_eq!(wav.read(1).unwrap(), [0.0, 0.5, -1.0]);
        assert!(wav.read(1).unwrap().is_empty());
    }

    #[test]
    fn says_what_does_not_fit() {
        let error = |f: &[u8]| Wav::new(f).err().unwrap();
        assert!(error(&file(44100, 2, b"", &[0])).contains("44100 Hz, 2 channel(s), 16 bit; give a WAV of 16000 Hz"));
        assert!(error(b"OggS and something more").contains("not a WAV"));
        assert!(error(b"RIFF").contains("not a whole WAV"));
        assert!(error(&file(16000, 1, b"", &[0])[..20]).contains("not a whole WAV"));
    }
}
