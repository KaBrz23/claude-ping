package sys

import "testing"

var fakeVoices = []Voice{
	{Name: "Microsoft Maria Desktop", ID: "Microsoft Maria Desktop", Lang: "pt-BR", Engine: "sapi"},
	{Name: "Microsoft Maria", ID: "Microsoft Maria", Lang: "pt-BR", Engine: "onecore"},
	{Name: "Microsoft Daniel", ID: "Microsoft Daniel", Lang: "pt-BR", Engine: "onecore"},
	{Name: "Microsoft Helia", ID: "Microsoft Helia", Lang: "pt-PT", Engine: "onecore"},
	{Name: "Microsoft Zira Desktop", ID: "Microsoft Zira Desktop", Lang: "en-US", Engine: "sapi"},
	{Name: "Microsoft Jenny Online (Natural)", ID: "Microsoft Jenny Online (Natural)", Lang: "en-US", Engine: "onecore"},
	{Name: "Microsoft Sabina", ID: "Microsoft Sabina", Lang: "es-MX", Engine: "onecore"},
	{Name: "Microsoft Elvira (Natural)", ID: "Microsoft Elvira (Natural)", Lang: "es-ES", Engine: "onecore"},
}

func TestPickVoice(t *testing.T) {
	cases := []struct{ lang, want, name string }{
		{"pt-br", "", "Microsoft Daniel"},    // onecore > sapi; empate desfeito pelo nome
		{"en", "", "Microsoft Zira Desktop"}, // a "Online" é descartada
		{"es", "", "Microsoft Elvira (Natural)"},
		{"pt-br", "helia", "Microsoft Helia"},           // pedido do usuário por trecho
		{"pt-br", "microsoft maria", "Microsoft Maria"}, // exato
		{"pt-br", "inexistente", "Microsoft Daniel"},    // pedido que não existe cai no automático
	}
	for _, c := range cases {
		v, ok := PickVoice(fakeVoices, c.lang, c.want)
		if !ok || v.Name != c.name {
			t.Errorf("PickVoice(%q,%q) = %q,%v; want %q", c.lang, c.want, v.Name, ok, c.name)
		}
	}
	if _, ok := PickVoice(fakeVoices[:3], "en", ""); ok {
		t.Error("sem voz do idioma deveria devolver false")
	}
	if _, ok := PickVoice(nil, "pt-br", ""); ok {
		t.Error("lista vazia")
	}
	// qualidade: Premium vence a básica no mesmo idioma
	vs := []Voice{{Name: "Luciana", ID: "Luciana", Lang: "pt-BR", Engine: "say"}, {Name: "Luciana (Premium)", ID: "Luciana (Premium)", Lang: "pt-BR", Engine: "say"}}
	if v, _ := PickVoice(vs, "pt-br", ""); v.Name != "Luciana (Premium)" {
		t.Errorf("premium: %q", v.Name)
	}
	// vozes de brincadeira do macOS não entram
	if _, ok := PickVoice([]Voice{{Name: "Zarvox", ID: "Zarvox", Lang: "en-US", Engine: "say"}}, "en", ""); ok {
		t.Error("novelty")
	}
}

func TestLcidTag(t *testing.T) {
	for in, want := range map[string]string{"416": "pt-BR", "409": "en-US", "40A": "es-ES", "80A": "es-MX", "816": "pt-PT", "1409": "en", "xyz": ""} {
		if got := lcidTag(in); got != want {
			t.Errorf("lcidTag(%q)=%q want %q", in, got, want)
		}
	}
}

func TestParseSayVoices(t *testing.T) {
	out := "Luciana             pt_BR    # Olá! Meu nome é Luciana.\nEddy (Portuguese (Brazil)) pt_BR    # Olá!\nAlex                en_US    # Hello\nlixo\n"
	vs := parseSayVoices(out)
	if len(vs) != 3 || vs[0].Name != "Luciana" || vs[0].Lang != "pt-BR" || vs[1].Name != "Eddy (Portuguese (Brazil))" {
		t.Fatalf("%+v", vs)
	}
}

func TestParseEspeakVoices(t *testing.T) {
	out := "Pty Language       Age/Gender VoiceName          File                 Other Languages\n 5  pt-br           --/M      Portuguese_(Brazil) roa/pt-BR            (pt 5)\n 5  en-gb           --/M      English_(Great_Britain) gmw/en\n"
	vs := parseEspeakVoices(out)
	if len(vs) != 2 || vs[0].ID != "pt-br" || vs[0].Name != "Portuguese_(Brazil)" {
		t.Fatalf("%+v", vs)
	}
	if v, ok := PickVoice(vs, "pt-br", ""); !ok || v.ID != "pt-br" {
		t.Errorf("%+v", v)
	}
}
