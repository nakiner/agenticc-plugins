//! The module of the plugin tinyasr: reads events from stdin, a JSON object a line, and
//! answers recordings with their text. See docs/speech-and-files.md.

mod wav;

use flate2::read::GzDecoder;
use serde_json::{Value, json};
use std::fs::File;
use std::io::{BufRead, Read, Write};
use tinyasr::{DEFAULT_BEAM, Files, Models, Transcription, Word, lid};

/// Where agenticc puts the downloaded files.
const FILES: &str = "/files/";
/// Models kept in memory, which `memory_mb` of plugin.json leaves room for.
const KEPT: usize = 2;
/// Seconds of a recording in memory at a time. The language is heard in the first of them.
const BLOCK: usize = 60;
/// Speech less probable than this to be in a chosen language is in another one, if it has `SURE` samples, 3 s.
const FOREIGN: f32 = 0.02;
const SURE: usize = 3 * 16000;
/// How much an expected word is favoured. More hears more of them, and more of them where nobody said one.
const EXPECTED: f32 = 1.0;

/// A language: its name in the settings, its code in the model, the model's file.
struct Lang {
    name: &'static str,
    code: &'static str,
    file: &'static str,
}

impl Lang {
    fn here(&self) -> bool {
        File::open(format!("{FILES}{}", self.file)).is_ok()
    }
}

fn all_langs() -> Vec<Lang> {
    let lines = include_str!("languages.tsv").lines().map(|line| line.split('\t'));
    lines.map(|mut f| Lang { name: f.next().unwrap(), code: f.next().unwrap(), file: f.next().unwrap() }).collect()
}

fn main() {
    let mut recognizer = Recognizer { langs: all_langs(), vad: None, lid: None, models: Vec::new() };
    let mut out = std::io::stdout();
    for line in std::io::stdin().lock().lines() {
        let Ok(line) = line else { return };
        if line.trim().is_empty() {
            continue;
        }
        let event: Value = serde_json::from_str(&line).unwrap_or_default();
        let (path, action) = match event["event"].as_str() {
            Some("audio") => (&event["file"], "text"),
            Some("command") => (&event["args"]["file"]["path"], "done"),
            _ => (&Value::Null, ""), // start: a model is loaded when a recording needs it
        };
        if let Some(path) = path.as_str() {
            let answer = match recognizer.transcribe(path, &event) {
                Ok(text) => json!({"do": action, "text": text}),
                Err(error) => json!({"do": "done", "error": error}),
            };
            let _ = writeln!(out, "{answer}");
        }
        let _ = writeln!(out, "{}", json!({"do": "end"}));
    }
}

struct Recognizer {
    langs: Vec<Lang>,
    vad: Option<Vec<u8>>,
    lid: Option<lid::Model>,
    models: Vec<(&'static str, Models)>, // by file, the one used last at the end
}

impl Recognizer {
    fn transcribe(&mut self, path: &str, event: &Value) -> Result<String, String> {
        let file = File::open(path).map_err(|e| format!("the recording cannot be read: {e}"))?;
        let mut wav = wav::Wav::new(file)?;
        let mut block = wav.read(BLOCK)?;
        let chosen = chosen(&self.langs, event)?;
        let at = self.pick(&chosen, &block)?;
        let (code, file) = (self.langs[at].code, self.langs[at].file);

        let mut text = String::new();
        let mut recording = Transcription::new(self.model(file)?, code, DEFAULT_BEAM)?;
        let words = event["settings"]["words"].as_array();
        recording.set_context_phrases(&words.into_iter().flatten().filter_map(Value::as_str).collect::<Vec<_>>(), EXPECTED);
        while !block.is_empty() {
            recording.push(&block);
            append(&mut text, &mut recording);
            block = wav.read(BLOCK)?;
        }
        recording.finish();
        append(&mut text, &mut recording);
        if text.is_empty() { Err("no speech was recognised in the recording".into()) } else { Ok(text) }
    }

    /// The language of a recording among the chosen ones.
    fn pick(&mut self, chosen: &[usize], audio: &[f32]) -> Result<usize, String> {
        let Some(&first) = chosen.iter().find(|&&i| self.langs[i].here()) else { return Err(self.missing(chosen)) };
        if chosen.len() == 1 {
            return Ok(first);
        }
        if self.lid.is_none() {
            let mut lid = lid::Model::from_bytes(&unzip("tinylid.bin.gz")?)?;
            lid.set_vad(self.vad()?)?;
            self.lid = Some(lid);
        }
        let lid = self.lid.as_ref().unwrap();
        let codes: Vec<&str> = chosen.iter().map(|&i| self.langs[i].code).collect();
        let Some((code, p)) = lid.detect(audio, &codes) else { return Ok(first) }; // nobody speaks
        if p < FOREIGN && lid.speech(audio).is_some_and(|speech| speech.len() >= SURE) {
            return Err(format!("the speech sounds like none of the languages chosen in Settings, Plugins, tinyasr: {}", self.names(chosen)));
        }
        let at = chosen[codes.iter().position(|c| *c == code).unwrap_or(0)];
        if self.langs[at].here() { Ok(at) } else { Err(format!("the speech sounds like {}, and {}", self.langs[at].name, self.missing(&[at]))) }
    }

    fn names(&self, langs: &[usize]) -> String {
        langs.iter().map(|&i| self.langs[i].name).collect::<Vec<_>>().join(", ")
    }

    fn missing(&self, langs: &[usize]) -> String {
        format!(
            "the model is not downloaded for: {}. Tick the language in Settings, Plugins, tinyasr, and download it there, or run: agenticc plugin files tinyasr --download",
            self.names(langs)
        )
    }

    fn vad(&mut self) -> Result<&[u8], String> {
        if self.vad.is_none() {
            self.vad = Some(unzip("silero_vad.onnx.gz")?);
        }
        Ok(self.vad.as_deref().unwrap())
    }

    fn model(&mut self, file: &'static str) -> Result<&Models, String> {
        if let Some(at) = self.models.iter().position(|(name, _)| *name == file) {
            let used = self.models.remove(at);
            self.models.push(used);
        } else {
            if self.models.len() == KEPT {
                self.models.remove(0); // before the next one is read
            }
            let asr = unzip(file)?;
            let models = Models::load(Files { asr: &asr, vad: self.vad()? })?;
            self.models.push((file, models));
        }
        Ok(&self.models.last().unwrap().1)
    }
}

/// The places in langs of the languages a recording may be in: the one the event names, or
/// those of the settings.
fn chosen(langs: &[Lang], event: &Value) -> Result<Vec<usize>, String> {
    let named = event["language"].as_str().filter(|code| *code != "auto");
    let ticked = event["settings"]["languages"].as_array();
    let wanted = |lang: &Lang| match named {
        Some(code) => lang.code.split('-').next() == code.split(['-', '_']).next(),
        None => ticked.is_some_and(|names| names.iter().any(|name| name == lang.name)),
    };
    let found: Vec<usize> = (0..langs.len()).filter(|&i| wanted(&langs[i])).collect();
    match named {
        _ if !found.is_empty() => Ok(found),
        Some(code) => Err(format!("there is no model for the language {code}")),
        None => Err("no language is chosen: tick one in Settings, Plugins, tinyasr, and download its model there".into()),
    }
}

fn unzip(name: &str) -> Result<Vec<u8>, String> {
    let file = File::open(format!("{FILES}{name}")).map_err(|_| format!("{name} is not there; run: agenticc plugin files tinyasr --download"))?;
    let size = file.metadata().map_or(0, |m| m.len() as usize);
    let mut bytes = Vec::with_capacity(size / 5 * 6); // the models are 13 % larger unzipped
    GzDecoder::new(file).read_to_end(&mut bytes).map_err(|e| format!("{name} cannot be read: {e}"))?;
    Ok(bytes)
}

fn append(text: &mut String, pieces: impl Iterator<Item = Vec<Word>>) {
    for word in pieces.flatten() {
        if !text.is_empty() && !word.join {
            text.push(' ');
        }
        text.push_str(&word.text);
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn names(event: Value) -> Result<Vec<&'static str>, String> {
        let langs = all_langs();
        Ok(chosen(&langs, &event)?.into_iter().map(|i| langs[i].name).collect())
    }

    #[test]
    fn languages_of_an_event() {
        let settings = json!({"languages": ["Russian", "English", "Klingon"]});
        assert_eq!(names(json!({"language": "auto", "settings": settings})).unwrap(), ["English", "Russian"]);
        assert_eq!(names(json!({"settings": settings})).unwrap(), ["English", "Russian"]);
        assert_eq!(names(json!({"language": "fr", "settings": settings})).unwrap(), ["French"]);
        assert_eq!(names(json!({"language": "pt-BR"})).unwrap(), ["Portuguese"]);
        assert!(names(json!({"settings": {"languages": []}})).unwrap_err().contains("no language is chosen"));
        assert!(names(json!({"language": "xx", "settings": settings})).unwrap_err().contains("language xx"));
    }

    #[test]
    fn words_are_joined() {
        let word = |text: &str, join| Word { text: text.into(), start: 0.0, end: 0.0, join };
        let mut text = String::new();
        append(&mut text, [vec![word("Hello,", false), word("world", false)], vec![word("!", true)]].into_iter());
        assert_eq!(text, "Hello, world!");
    }
}
