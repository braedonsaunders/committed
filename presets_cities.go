package main

// Cities and regions for committed. They sit alongside the country presets,
// so a developer in Toronto is ranked in Toronto, Ontario and Canada.
func init() {
	for name, preset := range map[string]QueryPreset{
		"toronto":          {title: "Toronto", include: []string{"toronto"}},
		"vancouver":        {title: "Vancouver", include: []string{"vancouver"}, exclude: []string{"washington"}},
		"montreal":         {title: "Montréal", include: []string{"montreal", "montréal"}},
		"ottawa":           {title: "Ottawa", include: []string{"ottawa"}},
		"calgary":          {title: "Calgary", include: []string{"calgary"}},
		"waterloo":         {title: "Waterloo", include: []string{"waterloo+ontario", "waterloo+on", "kitchener", "waterloo+canada"}},
		"ontario":          {title: "Ontario", include: []string{"ontario", "toronto", "ottawa", "mississauga", "kitchener", "waterloo+ontario", "hamilton+ontario", "london+ontario"}, exclude: []string{"california"}},
		"british columbia": {title: "British Columbia", include: []string{"british+columbia", "vancouver+bc", "vancouver+canada", "victoria+bc", "burnaby", "surrey+bc"}},
		"quebec province":  {title: "Québec", include: []string{"quebec", "québec", "montreal", "montréal"}},
		"san francisco":    {title: "San Francisco", include: []string{"san+francisco", "sf+bay+area", "bay+area"}},
		"new york":         {title: "New York", include: []string{"new+york", "nyc", "brooklyn", "manhattan"}},
		"seattle":          {title: "Seattle", include: []string{"seattle"}},
		"london":           {title: "London", include: []string{"london"}, exclude: []string{"ontario", "canada"}},
		"berlin":           {title: "Berlin", include: []string{"berlin"}},
		"paris":            {title: "Paris", include: []string{"paris"}, exclude: []string{"texas"}},
		"amsterdam":        {title: "Amsterdam", include: []string{"amsterdam"}},
		"bangalore":        {title: "Bengaluru", include: []string{"bangalore", "bengaluru"}},
		"tokyo":            {title: "Tokyo", include: []string{"tokyo", "東京"}},
		"sydney":           {title: "Sydney", include: []string{"sydney"}, exclude: []string{"nova+scotia"}},
	} {
		if _, exists := PRESETS[name]; !exists {
			PRESETS[name] = preset
		}
	}
}
