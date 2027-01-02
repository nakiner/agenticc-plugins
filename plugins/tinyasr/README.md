# Dictation (tinyasr)

Speak instead of typing: a button under the message field turns your speech into text. Everything happens on this
computer; no recording and no text is sent anywhere. Only the models are downloaded, from Hugging Face, when you ask for it.

**Set up**

1. Settings, Plugins: install tinyasr and switch it on.
2. In its settings tick the languages you speak. English and Russian are ticked at first.
3. Press the download there, or run `agenticc plugin files tinyasr --download`. You get only the models of what you
   ticked: 30–40 MB for each, and one often serves several languages, such as English, Russian and Ukrainian. With them
   come 6 MB for hearing when somebody speaks, and in which language.

To add a language later, tick it and download again.

**Use.** Press the microphone, speak, press it again. The text comes to the cursor and is not sent. In a shell a file works too:

```sh
agenticc tinyasr transcribe note.wav
```

It has to be a WAV of 16 kHz, mono, 16 bit. Make one with `ffmpeg -i recording.m4a -ar 16000 -ac 1 -c:a pcm_s16le note.wav`.

**Several languages.** Each recording is taken to be in one language, the one among the ticked and downloaded ones it sounds
most like. Tick only what you speak: close languages, such as Russian and Ukrainian, are easily mixed up in a recording of
a few seconds. Speech of 3 seconds or more that is clearly in none of the ticked languages gives an error instead of nonsense, and
so does speech in a ticked language whose model is not downloaded. With a single language ticked nothing is compared.

**Words to expect.** Terms and names are misheard more often than ordinary words: «пулл реквест» becomes «пул реквист». The
setting lists those to listen for, written as you want them: at first common terms of programming, such as `pull request`
and `PostgreSQL`. Add your own, up to 64 in all. It helps often, not always.

**Languages.** Afrikaans, Albanian, Amharic, Arabic, Armenian, Assamese, Azerbaijani, Bashkir, Belarusian, Bengali, Bosnian,
Bulgarian, Burmese, Cantonese, Chinese, Croatian, Czech, Danish, Dutch, English, Estonian, Finnish, French, Georgian, German,
Greek, Gujarati, Hebrew, Hindi, Hungarian, Icelandic, Indonesian, Italian, Japanese, Kannada, Kazakh, Khmer, Korean, Kurdish,
Kyrgyz, Lao, Latvian, Lithuanian, Macedonian, Malay, Malayalam, Marathi, Mongolian, Norwegian, Odia, Persian, Polish,
Portuguese, Punjabi, Romanian, Russian, Serbian, Sinhala, Slovak, Slovenian, Spanish, Swedish, Tajik, Tamil, Tatar, Telugu,
Thai, Turkish, Turkmen, Ukrainian, Urdu, Uzbek, Vietnamese. How well each works:
[the measurements of tinyasr](https://github.com/dkaraush/tinyasr#models).

**Where it comes from.** [tinyasr](https://github.com/dkaraush/tinyasr) and its models, under the Apache License 2.0. The
models were trained mainly on [YODAS](https://huggingface.co/datasets/espnet/yodas3) (ESPnet,
[CC BY 3.0](https://creativecommons.org/licenses/by/3.0/)); the Uzbek one together with [kotib.ai](https://kotib.ai/).
Speech is found with [Silero VAD](https://github.com/snakers4/silero-vad) (MIT). More in `NOTICE`. The source of the
module is [src/tinyasr](https://github.com/nakiner/agenticc-plugins/tree/main/src/tinyasr).
