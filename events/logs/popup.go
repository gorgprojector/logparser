package logs

type Popup struct {
	Title string
	Body  string
}

func (p Popup) Summary() string {
	return p.Title
}
