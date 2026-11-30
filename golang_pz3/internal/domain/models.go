package domain

import "time"

type District struct {
	ID          int
	Name        string
	Description *string
}

type Style struct {
	ID          int
	Name        string
	Description *string
}

type Architect struct {
	ID        int
	FullName  string
	BirthYear *int
	Biography *string
}

type Monument struct {
	ID          int
	Name        string
	Address     string
	BuiltYear   *int
	Description *string
	DistrictID  int
	StyleID     int
	ArchitectID int
}

type Visit struct {
	ID         int
	MonumentID int
	VisitDate  time.Time
	Notes      *string
}

type MonumentDetails struct {
	Monument
	DistrictName  string
	StyleName     string
	ArchitectName string
}

type Lookup struct {
	ID   int
	Name string
}

type MonumentOptions struct {
	Districts  []Lookup
	Styles     []Lookup
	Architects []Lookup
}

type VisitDetails struct {
	Visit
	MonumentName string
}
