package openai

import "engine/internal/adapters"

// pricing is where OpenAI publishes its prices.
const pricing = "https://developers.openai.com/api/docs/pricing"

// The media the model families take and make.
var (
	text       = []adapters.Medium{adapters.MediumText}
	textImage  = []adapters.Medium{adapters.MediumText, adapters.MediumImage}
	textAudio  = []adapters.Medium{adapters.MediumText, adapters.MediumAudio}
	imageOut   = []adapters.Medium{adapters.MediumImage}
	realtimeIn = []adapters.Medium{adapters.MediumText, adapters.MediumAudio, adapters.MediumImage}
)

// facts is the entry of a model priced by hand, read from the pricing page
// on a date.
func facts(class adapters.ModelClass, in, out []adapters.Medium, read string, price adapters.Price) adapters.ModelFacts {
	return adapters.ModelFacts{Class: class, In: in, Out: out, Price: price, Read: read, Source: pricing}
}

// listed is the entry of a model whose price the price list holds under the
// model's own id.
func listed(model string, class adapters.ModelClass, in, out []adapters.Medium) adapters.ModelFacts {
	return adapters.ModelFacts{Class: class, In: in, Out: out, PriceListID: model}
}

// docs is a model's page in OpenAI's docs, where its context window is read.
func docs(model string) string { return "https://developers.openai.com/api/docs/models/" + model }

// Models is OpenAI's model table: what each model takes and makes, and a
// story or speech model's context window as its docs page gives it. The text
// models' prices come from the price list; the others' are kept here by hand,
// in dollars per million tokens.
//
// Image models are priced at the text rate, as the engine sends no image in;
// PerImage stays zero because the reported output tokens already price the
// picture. The speaking and hearing models bill text and audio tokens apart.
// GPT-Live bills per second a session stays open, so a silent minute costs a
// minute.
var Models = adapters.ModelTable{
	"gpt-6.2-sol":   listed("gpt-6.2-sol", adapters.ModelClassText, textImage, text).Windowed(1_050_000, "2026-11-22", docs("gpt-6.2-sol")),
	"gpt-6.1-terra": listed("gpt-6.1-terra", adapters.ModelClassText, textImage, text).Windowed(1_050_000, "2026-11-22", docs("gpt-6.1-terra")),
	"gpt-6-luna":    listed("gpt-6-luna", adapters.ModelClassText, textImage, text).Windowed(1_050_000, "2026-11-25", docs("gpt-6-luna")),
	"gpt-5.6-luna":  listed("gpt-5.6-luna", adapters.ModelClassText, textImage, text).Windowed(1_050_000, "2026-11-22", docs("gpt-5.6-luna")),

	"gpt-image-2.6-flare": facts(adapters.ModelClassImage, textImage, imageOut, "2026-11-24", adapters.Price{InputPerMTok: 5.00, CachedInputPerMTok: 1.25, OutputPerMTok: 30.00}),
	"gpt-image-2.5-flare": facts(adapters.ModelClassImage, textImage, imageOut, "2026-08-11", adapters.Price{InputPerMTok: 5.00, CachedInputPerMTok: 1.25, OutputPerMTok: 30.00}),

	"gpt-realtime-2.1": facts(adapters.ModelClassTextAndAudio, realtimeIn, textAudio, "2026-11-21", adapters.Price{
		InputPerMTok: 4.00, CachedInputPerMTok: 0.40, OutputPerMTok: 24.00,
		AudioInputPerMTok: 32.00, CachedAudioInputPerMTok: 0.40, AudioOutputPerMTok: 64.00,
	}).Windowed(128_000, "2026-11-22", docs("gpt-realtime-2.1")),
	"gpt-realtime-2.1-mini": facts(adapters.ModelClassTextAndAudio, realtimeIn, textAudio, "2026-11-21", adapters.Price{
		InputPerMTok: 0.60, CachedInputPerMTok: 0.06, OutputPerMTok: 2.40,
		AudioInputPerMTok: 10.00, CachedAudioInputPerMTok: 0.30, AudioOutputPerMTok: 20.00,
	}).Windowed(128_000, "2026-11-22", docs("gpt-realtime-2.1-mini")),
	// No cached rate is listed.
	"gpt-audio-1.5": facts(adapters.ModelClassTextAndAudio, textAudio, textAudio, "2026-11-22", adapters.Price{
		InputPerMTok: 2.50, OutputPerMTok: 10.00, AudioInputPerMTok: 32.00,
	}),

	"gpt-live-1.2": facts(adapters.ModelClassLive, textAudio, textAudio, "2026-12-27", adapters.Price{AudioPerMinute: 0.05}),
	"gpt-live-1.1": facts(adapters.ModelClassLive, textAudio, textAudio, "2026-11-25", adapters.Price{AudioPerMinute: 0.05}),
	"gpt-live-1":   facts(adapters.ModelClassLive, textAudio, textAudio, "2026-08-11", adapters.Price{AudioPerMinute: 0.05}),
}
