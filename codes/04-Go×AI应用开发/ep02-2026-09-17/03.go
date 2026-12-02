func get_weather(city string) string {
	switch strings.ToLower(city) {
	case "paris":
		return `{"city":"Paris","temp_c":18,"condition":"sunny"}`
	case "tokyo":
		return `{"city":"Tokyo","temp_c":22,"condition":"cloudy"}`
	default:
		return `{"city":"` + city + `","temp_c":20,"condition":"unknown"}`
	}
}
