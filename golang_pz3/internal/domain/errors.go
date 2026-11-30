package domain

import "errors"

var ErrMonumentNotFound = errors.New("пам'ятку не знайдено")

var ErrMonumentHasVisits = errors.New("пам'ятка має зареєстровані відвідування")

var ErrDistrictNotFound = errors.New("район не знайдено")
var ErrDistrictNameExists = errors.New("район із такою назвою вже існує")
var ErrDistrictInUse = errors.New("район використовується пам'ятками")

var ErrStyleNotFound = errors.New("стиль не знайдено")
var ErrStyleNameExists = errors.New("стиль із такою назвою вже існує")
var ErrStyleInUse = errors.New("стиль використовується пам'ятками")

var ErrArchitectNotFound = errors.New("архітектора не знайдено")
var ErrArchitectInUse = errors.New("архітектор використовується пам'ятками")
var ErrVisitNotFound = errors.New("відвідування не знайдено")
var ErrVisitMonument = errors.New("вибрана пам'ятка не існує")
