package meeting

import (
	"bytes"
	"encoding/json"
	"strings"
)

const (
	ContextTokens = 20480
	AnswerTokens  = 4000
	ExtraTokens   = 450
	PieceTokens   = ContextTokens - AnswerTokens - ExtraTokens
	joinTokens    = 600

	maxTopics  = 25
	maxDecided = 15
	maxTodo    = 20
	maxOpen    = 10
)

var languageNames = map[string]string{
	"de": "German", "en": "English", "es": "Spanish", "fr": "French",
	"it": "Italian", "pl": "Polish", "ru": "Russian", "uk": "Ukrainian",
}

func Known(lang string) bool { return languageNames[lang] != "" }

const instructionText = `You write the minutes of a meeting from its transcript. The transcript comes from a speech recognizer: it has no speaker names, little punctuation, and some words are misheard. Every line starts with the time it was said. Write in {language}, in plain full sentences. Use only what is said in the transcript and never guess. If a word is clearly misheard and the meaning does not follow from the context, leave the item out.

Fill the fields in this order.
"title": the subject of the conversation, up to 8 words, without words like "meeting" or "minutes".
"brief": two or three sentences for somebody who was not there.
"topics": what was talked about, in the order of the conversation. "name" is the topic in a few words, "text" is one or two sentences with the substance: what was reported, what is new, what the trouble is. When people report on their work one after another, give one entry for each report; this is then the main part.
"decided": only what the participants chose or agreed on together and did not cancel later. A suggestion, an opinion or a fact somebody reported is not a decision.
"todo": only work that somebody said they or another person will do after the meeting. "what" is the work itself, a full phrase with a verb, never just a name. "who" is a name or a role said in the transcript, otherwise an empty string. "when" is a deadline said in the transcript, otherwise an empty string; it is never the time of a line.
"open": questions asked in the meeting that nobody answered before it ended.

"at" is the time of the transcript line the entry comes from, as HH:MM:SS. Do not write times inside the texts. Do not repeat the same thing in two lists. A short list is better than a weak entry; if there is nothing, leave the list empty.`

const joinText = `You get the minutes of one long conversation, written part by part, in order. Write in {language}. Use only what is written there and never guess.
"title": the subject of the whole conversation, up to 8 words, without words like "meeting" or "minutes".
"brief": two or three sentences about the whole conversation for somebody who was not there.`

const skeletonText = "\n\nAnswer with one JSON object of this shape and nothing else: "

const instructionSkeleton = `{"title": "", "brief": "", "topics": [{"name": "", "text": "", "at": "HH:MM:SS"}], "decided": [{"text": "", "at": "HH:MM:SS"}], "todo": [{"what": "", "who": "", "when": "", "at": "HH:MM:SS"}], "open": [{"text": "", "at": "HH:MM:SS"}]}`

const joinSkeleton = `{"title": "", "brief": ""}`

func inLanguage(text, lang string) string {
	return strings.ReplaceAll(text, "{language}", languageNames[lang])
}

func Instruction(lang string) string { return inLanguage(instructionText, lang) }

func JoinInstruction(lang string) string { return inLanguage(joinText, lang) }

type field struct {
	key   string
	value any
}

type object []field

func plainJSON(v any) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(b.Bytes(), "\n"), nil
}

func (o object) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, f := range o {
		if i > 0 {
			b.WriteByte(',')
		}
		k, err := plainJSON(f.key)
		if err != nil {
			return nil, err
		}
		v, err := plainJSON(f.value)
		if err != nil {
			return nil, err
		}
		b.Write(k)
		b.WriteByte(':')
		b.Write(v)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

func anyString() object { return object{{"type", "string"}} }

func upTo(n int) object { return object{{"type", "string"}, {"maxLength", n}} }

func atLeast(n int) object { return object{{"type", "string"}, {"minLength", n}} }

func shape(props object) object {
	names := make([]string, len(props))
	for i, p := range props {
		names[i] = p.key
	}
	return object{{"type", "object"}, {"properties", props}, {"required", names}, {"additionalProperties", false}}
}

func listOf(most int, props object) object {
	return object{{"type", "array"}, {"maxItems", most}, {"items", shape(props)}}
}

func timeSchema(lines []Line) object {
	var hours []string
	seen := map[string]bool{}
	for _, l := range lines {
		if h := l.Clock[:2]; !seen[h] {
			seen[h] = true
			hours = append(hours, h)
		}
	}
	return object{{"type", "string"}, {"pattern", "^(" + strings.Join(hours, "|") + "):[0-5][0-9]:[0-5][0-9]$"}}
}

func schemaWith(at object) object {
	return shape(object{
		{"title", upTo(100)},
		{"brief", anyString()},
		{"topics", listOf(maxTopics, object{{"name", upTo(100)}, {"text", atLeast(30)}, {"at", at}})},
		{"decided", listOf(maxDecided, object{{"text", atLeast(15)}, {"at", at}})},
		{"todo", listOf(maxTodo, object{{"what", atLeast(15)}, {"who", upTo(60)}, {"when", upTo(60)}, {"at", at}})},
		{"open", listOf(maxOpen, object{{"text", atLeast(15)}, {"at", at}})},
	})
}

func schemaFor(lines []Line) object { return schemaWith(timeSchema(lines)) }

func joinSchema() object {
	return shape(object{{"title", upTo(100)}, {"brief", anyString()}})
}

type question struct {
	system   string
	user     string
	schema   object
	skeleton string
	temp     float64
	limit    int
}

func partQuestion(lang string, lines []Line, temp float64) question {
	return question{system: Instruction(lang), user: Body(lines), schema: schemaFor(lines), skeleton: instructionSkeleton, temp: temp, limit: AnswerTokens}
}

func joinQuestion(lang string, parts []Summary, temp float64) question {
	return question{system: JoinInstruction(lang), user: minutesOf(parts), schema: joinSchema(), skeleton: joinSkeleton, temp: temp, limit: joinTokens}
}

func messages(system, user string) []object {
	return []object{
		{{"role", "system"}, {"content", system}},
		{{"role", "user"}, {"content", user}},
	}
}

func (q question) format() object {
	return object{{"type", "json_schema"}, {"json_schema", object{{"name", "minutes"}, {"strict", true}, {"schema", q.schema}}}}
}

func (q question) engineRequest() object {
	return object{
		{"messages", messages(q.system, q.user)},
		{"temperature", q.temp},
		{"max_tokens", q.limit},
		{"stream", true},
		{"stream_options", object{{"include_usage", true}}},
		{"return_progress", true},
		{"cache_prompt", false},
		{"chat_template_kwargs", object{{"enable_thinking", false}}},
		{"response_format", q.format()},
	}
}

func (q question) serverRequest(model string, plain bool) object {
	system := q.system
	if plain {
		system += skeletonText + q.skeleton
	}
	out := object{
		{"model", model},
		{"messages", messages(system, q.user)},
		{"temperature", q.temp},
	}
	if q.limit > 0 {
		out = append(out, field{"max_tokens", q.limit})
	}
	out = append(out, field{"stream", true}, field{"stream_options", object{{"include_usage", true}}})
	if !plain {
		out = append(out, field{"response_format", q.format()})
	}
	return out
}
