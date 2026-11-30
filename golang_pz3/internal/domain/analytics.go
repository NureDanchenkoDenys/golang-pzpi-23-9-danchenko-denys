package domain

type Totals struct {
	Districts  int
	Styles     int
	Architects int
	Monuments  int
	Visits     int
}

type CountItem struct {
	ID    int
	Name  string
	Count int
}

type Analytics struct {
	Totals       Totals
	ByDistrict   []CountItem
	ByStyle      []CountItem
	Ranking      []CountItem
	MostVisited  []CountItem
	LeastVisited []CountItem
}
