package repository

import (
	"fmt"
	"strings"
)

type Repository struct {
}

func NewRepository() (*Repository, error) {
	return &Repository{}, nil
}

// Структура княжества.
type Principality struct {
	ID          int
	Name        string
	Year0       string
	Year1       string
	Description string
	Image       string
}

// Структура для М-М таблицы (княжество его площадь и население).
type PopulationPrincipality struct {
	PrincipalityID  int
	Area            int
	TotalPopulation int
}

// Структура заявки на расчет населения.
type Population struct {
	ID                          int
	CreateDate                  string
	FormDate                    string
	FinishDate                  string
	Status                      string
	CreatorID                   string
	ModeratorID                 string
	ResearcherName              string
	ArrPopulationPrincipalities []PopulationPrincipality
}

func (r *Repository) GetPrincipalities() ([]Principality, error) {
	arrPrincipalities := []Principality{
		{
			ID:    1,
			Name:  "Великое княжество Тверское",
			Year0: "1247",
			Year1: "1485",
			Description: `Тверское княжество возникло в 1247 году как одно из крупных владений Северо-Восточной Руси, 
						  выделившееся из земель потомков Всеволода Большое Гнездо. Его столицей стал город Тверь, 
						  расположенный в выгодном торговом месте на Волге. Уже в конце XIII века княжество превратилось
						  в одного из лидеров среди русских земель: в период правления Михаила Ярославича тверские 
						  князья смогли получить ярлык на великое княжение владимирское, что стало признанием их 
						  влияния в Орде и на Руси.`,
			Image: "image_principality_01.png",
		},
		{
			ID:    2,
			Name:  "Великое княжество Московское",
			Year0: "1263",
			Year1: "1547",
			Description: `Московское княжество постепенно усиливалось благодаря выгодному расположению в центре русских 
						  земель, став центром сбора дани для Золотой Орды. Его князья, начиная с Ивана Калиты, 
						  проводили дальновидную политику, накапливая земли и используя дипломатию в отношениях с 
						  Ордой и церковью. Именно Московское княжество стало главным центром объединения русских 
						  земель, что привело к свержению монголо-татарского ига и созданию единого Русского 
						  государства.`,
			Image: "image_principality_02.png",
		},
		{
			ID:    3,
			Name:  "Великое княжество Смоленское",
			Year0: "1054",
			Year1: "1514",
			Description: `Смоленское княжество существовало как отдельное образование с древнейших времен и являлось 
						  ключевым звеном в торговом пути "из варяг в греки". Оно отличалось ранним развитием элементов 
						  боярской республики, где власть князя ограничивалась влиятельными боярами и вече. Из-за своего
						  западного расположения княжество часто становилось объектом борьбы между Литвой и Русью, что 
						  в итоге привело к его включению в состав Великого княжества Литовского.`,
			Image: "image_principality_03.png",
		},
		{
			ID:    4,
			Name:  "Киевское княжество",
			Year0: "1100",
			Year1: "1471",
			Description: `После распада единой Киевской Руси в XII веке Киевское княжество сохраняло формальный статус 
						  центра и "стольного града", что приводило к постоянной борьбе за киевский престол между 
						  различными ветвями Рюриковичей. Однако его политическое и экономическое значение постепенно
						  падало в пользу новых региональных центров, таких как Владимир и Галич. После разорения 
						  монголами в 1240 году княжество окончательно ослабло и впоследствии вошло в состав Великого 
						  княжества Литовского.`,
			Image: "image_principality_04.png",
		},
		{
			ID:    5,
			Name:  "Новгородская республика",
			Year0: "1136",
			Year1: "1478",
			Description: `Новгородская республика представляла собой уникальное для русских земель боярское государство,
						  где власть князя была сильно ограничена. Высшим органом управления было вече, которое выбирало
						  ключевых должностных лиц, включая посадника и тысяцкого. Благодаря выгодному географическому 
						  положению, Новгород стал крупнейшим торговым центром на Балтике, являясь важным членом 
						  Ганзейского союза. Ее обширные владения простирались от Балтийского моря до Урала.`,
			Image: "image_principality_05.png",
		},
		{
			ID:    6,
			Name:  "Великое княжество Владимирское",
			Year0: "1157",
			Year1: "1389",
			Description: `Возникло на северо-восточных землях Руси и достигло расцвета при Андрее Боголюбском, который
						  перенес столицу из Суздаля во Владимир. В период раздробленности Владимирское княжество стало
						  центром политического влияния на Северо-Востоке. После установления монгольского владычества,
						  именно титул Великого князя Владимирского оставался главным на Руси, и его присвоение (ярлык) 
						  стало предметом ожесточенной борьбы между Москвой и Тверью.`,
			Image: "image_principality_06.png",
		},
		{
			ID:    7,
			Name:  "Галицко-Волынское княжество",
			Year0: "1199",
			Year1: "1349",
			Description: `Одно из крупнейших и сильнейших княжеств Юго-Западной Руси, образованное объединением 
						  Галицкого и Волынского княжеств. Достигло расцвета при Данииле Галицком.`,
			Image: "image_principality_07.png",
		},
		{
			ID:    8,
			Name:  "Черниговское княжество",
			Year0: "900",
			Year1: "1401",
			Description: `Одно из наиболее могущественных княжеств Юго-Западной Руси, образовавшееся при князе Романе 
						  Мстиславиче. Княжество располагалось на пересечении торговых путей, вело активную внешнюю 
						  политику и отличалось развитой боярской знатью, которая часто ограничивала власть князей. 
						  В период правления Даниила Галицкого достигло пика могущества, и он даже принял королевский 
						  титул. В XIV веке княжество было поделено между Польшей и Литвой.`,
			Image: "image_principality_08.png",
		},
		{
			ID:    9,
			Name:  "Полоцкое княжество",
			Year0: "900",
			Year1: "1307",
			Description: `Является одним из старейших княжеств, демонстрировавших высокую степень независимости от 
						  Киева. Благодаря своему выгодному положению на Западной Двине, Полоцк контролировал важный 
						  торговый путь "из варяг в греки". Долгое время княжество управлялось своей собственной 
						  династической ветвью (Изяславичами), которые часто выступали противниками киевских князей. 
						  В XIV веке княжество было окончательно присоединено к Великому княжеству Литовскому.`,
			Image: "image_principality_09.png",
		},
	}

	if len(arrPrincipalities) == 0 {
		return nil, fmt.Errorf("массив княжеств пуст")
	}

	return arrPrincipalities, nil
}

func (r *Repository) GetPrincipality(id int) (Principality, error) {
	arrPrincipalities, err := r.GetPrincipalities()

	if err != nil {
		return Principality{}, err
	}

	for _, principality := range arrPrincipalities {
		if principality.ID == id {
			return principality, nil
		}
	}

	return Principality{}, fmt.Errorf("княжество не найдено")
}

func (r *Repository) GetPrincipalitiesByName(name string) ([]Principality, error) {
	arrPrincipalities, err := r.GetPrincipalities()

	if err != nil {
		return []Principality{}, err
	}

	var arrRequiredPrincipalities []Principality

	for _, principality := range arrPrincipalities {
		if strings.Contains(strings.ToLower(principality.Name), strings.ToLower(name)) {
			arrRequiredPrincipalities = append(arrRequiredPrincipalities, principality)
		}
	}

	return arrRequiredPrincipalities, nil
}

func (r *Repository) GetPopulation(id int) Population {
	population := map[int]Population{
		1: {
			ID:         1,
			CreateDate: "10.09.2020",
			Status:     "В процессе",
			ArrPopulationPrincipalities: []PopulationPrincipality{
				{PrincipalityID: 6, Area: 8500},
				{PrincipalityID: 3, Area: 12000},
				{PrincipalityID: 1, Area: 10000},
				{PrincipalityID: 9, Area: 9000},
			},
		},
		2: {
			ID:         2,
			CreateDate: "10.09.2020",
			Status:     "В процессе",
			ArrPopulationPrincipalities: []PopulationPrincipality{
				{PrincipalityID: 5, Area: 15000},
				{PrincipalityID: 2, Area: 13000},
			},
		},
	}

	return population[id]
}

func (r *Repository) GetArrPrincipalitiesPopulation(id int) []Principality {
	population := r.GetPopulation(id)

	var arrPrincipalities []Principality

	for _, populationPrincipality := range population.ArrPopulationPrincipalities {
		principality, err := r.GetPrincipality(populationPrincipality.PrincipalityID)

		if err == nil {
			arrPrincipalities = append(arrPrincipalities, principality)
		}
	}

	return arrPrincipalities
}
