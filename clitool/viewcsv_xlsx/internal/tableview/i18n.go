package tableview

var lang = "zh"

func T(zh, en string) string {
	if lang == "en" {
		return en
	}
	return zh
}
