package i18n

import (
	"encoding/json"

	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

// list of embedded template files.
var files = []struct {
	name string
	data string
}{
	{
		name: "en-us.all.json",
		data: enUsall,
	}, {
		name: "es-es.all.json",
		data: esEsall,
	}, {
		name: "fr-fr.all.json",
		data: frFrall,
	}, {
		name: "zh-cn.all.json",
		data: zhCnall,
	},
}

// Bundle exposes loaded translation messages.
var Bundle = i18n.NewBundle(language.English)

func init() {
	Bundle.RegisterUnmarshalFunc("json", json.Unmarshal)
	for _, file := range files {
		Bundle.MustParseMessageFileBytes([]byte(file.data), file.name)
	}
}

//
// embedded template files.
//

// samples/i18n/files/en-us.all.json
var enUsall = `{
  "greeting": {
    "other": "Hello"
  },
  "welcome": {
    "other": "Welcome"
  }
}`

// samples/i18n/files/es-es.all.json
var esEsall = `{
  "greeting": {
    "other": ""
  },
  "welcome": {
    "other": ""
  }
}`

// samples/i18n/files/fr-fr.all.json
var frFrall = `{
  "greeting": {
    "other": "Bonjour"
  },
  "welcome": {
    "other": "Bienvenue"
  }
}`

// samples/i18n/files/zh-cn.all.json
var zhCnall = `{
  "greeting": {
    "other": "Hello"
  },
  "welcome": {
    "other": "Welcome"
  }
}`
