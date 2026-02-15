package main

import (
	"fmt"
	"slices"
	"strings"
)

// comm

var Places map[string]*Place

var items map[string]Item

var currPlayer Player

var actionList []string

type Place struct {
	TableItems    []Item
	ChairItems    []Item
	NextPlaces    []string
	InspectPrefix string
	MovePrefix    string
	Backpack      bool
	Closed        bool
}

type Player struct {
	Position    Place
	PlayerItems []Item
	BackPack    bool
}

type Item struct {
	Name       string
	Actions    []string
	ApplyItems []string
}

func init() {

	actionList = []string{"надеть", "взять", "применить"}

}

func main() {

	handleCommand("идти коридор")
}

func handleCommand(command string) string {

	strCommand := strings.Split(command, " ")

	switch {

	case strings.Contains(command, "осмотреться"):

		return currPlayer.Inspect()

	case strings.Contains(command, "идти"):

		return currPlayer.Move(command)

	case slices.Contains(actionList, strCommand[0]):

		return currPlayer.MakeAction(command)

	}

	return "неизвестная команда"

}

func initGame() {

	currPlayer = Player{

		Position:    Place{},
		PlayerItems: []Item{},
		BackPack:    false,
	}

	Places = make(map[string]*Place)

	items = make(map[string]Item)

	tea := Item{Name: "чай"}

	items["чай"] = tea

	Places["кухня"] = &Place{

		TableItems:    []Item{tea},
		ChairItems:    []Item{},
		NextPlaces:    []string{"коридор"},
		InspectPrefix: "ты находишься на кухне, ",
		MovePrefix:    "кухня, ничего интересного.",
		Backpack:      true,
		Closed:        false,
	}

	Places["улица"] = &Place{

		TableItems:    nil,
		ChairItems:    nil,
		NextPlaces:    []string{"домой"},
		InspectPrefix: "",
		MovePrefix:    "на улице весна.",
		Backpack:      false,
		Closed:        true,
	}

	Places["коридор"] = &Place{

		TableItems:    []Item{},
		ChairItems:    []Item{},
		NextPlaces:    []string{"кухня", "комната", "улица"},
		InspectPrefix: "",
		MovePrefix:    "",
		Backpack:      false,
		Closed:        false,
	}

	keys := Item{Name: "ключи", Actions: []string{"взять", "применить"}, ApplyItems: []string{"дверь"}}

	items["ключи"] = keys

	notes := Item{Name: "конспекты", Actions: []string{"взять"}}

	items["конспекты"] = notes

	backpack := Item{Name: "рюкзак", Actions: []string{"надеть"}}

	items["рюкзак"] = backpack

	Places["комната"] = &Place{

		TableItems:    []Item{keys, notes},
		ChairItems:    []Item{backpack},
		NextPlaces:    []string{"коридор"},
		InspectPrefix: "",
		MovePrefix:    "ты в своей комнате.",
		Backpack:      false,
		Closed:        false,
	}

}

func (p *Player) Inspect() string {

	currPosition := p.Position

	if currPosition.ChairItems == nil {

		p.Position = *Places["кухня"]

		return "ты находишься на кухне, на столе: чай, надо собрать рюкзак и идти в универ. можно пройти - коридор"

	}

	answer := currPosition.InspectPrefix

	gotTableItems := len(currPosition.TableItems) > 0

	if gotTableItems {

		strTableItems := joinNames(currPosition.TableItems)

		answer += "на столе: " + strTableItems

	}

	if len(currPosition.ChairItems) > 0 {

		strChairItems := joinNames(currPosition.ChairItems)

		if gotTableItems {

			answer += ", на стуле: " + strChairItems

		} else {

			answer += "на стуле: " + strChairItems
		}

	}

	if currPosition.Backpack {

		if p.BackPack {

			answer += ", надо идти в универ."

		} else {

			answer += ", надо собрать рюкзак и идти в универ."
		}
	} else if answer == "" {

		answer = "пустая комната."

	} else {

		answer += "."

	}

	NextPlaces := strings.Join(currPosition.NextPlaces, ", ")

	answer += " можно пройти - " + NextPlaces

	return answer

}

func (p *Player) Move(command string) string {

	commSlice := strings.Split(command, " ")

	if len(commSlice) < 2 {

		return "ошибка в команде"

	}

	strPlace := commSlice[1]

	currPos := p.Position

	newPos := *Places[strPlace]

	if newPos.Closed {

		return "дверь закрыта"
	}

	p.Position = newPos

	if !slices.Contains(currPos.NextPlaces, strPlace) {

		return fmt.Sprintf("нет пути в %s", strPlace)
	}

	answer := newPos.MovePrefix

	if newPos.TableItems != nil && len(newPos.TableItems) == 0 && len(newPos.ChairItems) == 0 {

		answer += "ничего интересного."
	}

	NextPlaces := strings.Join(newPos.NextPlaces, ", ")

	answer += " можно пройти - " + NextPlaces

	return answer

}

func (p *Player) MakeAction(command string) string {

	strSlice := strings.Split(command, " ")

	if len(strSlice) < 2 {

		return "неизвестная команда"
	}

	actionCommand := strSlice[0]

	item := items[strSlice[1]]

	if item.Name == "" && actionCommand == "применить" {

		return fmt.Sprintf("нет предмета в инвентаре - %s", strSlice[1])

	}

	if actionCommand == "взять" && !gotItem(p.Position.ChairItems, item.Name) && !gotItem(p.Position.TableItems, item.Name) {

		return "нет такого"
	}

	if !slices.Contains(item.Actions, actionCommand) {

		return "неизвестное действие для предмета"
	}

	switch {

	case actionCommand == "надеть":

		p.BackPack = true

		p.Position.removeItem(item)

		return fmt.Sprintf("вы надели: %s", item.Name)

	case actionCommand == "взять":

		if !p.BackPack {

			return "некуда класть"
		}

		p.PlayerItems = append(p.PlayerItems, item)

		p.Position.removeItem(item)

		return fmt.Sprintf("предмет добавлен в инвентарь: %s", item.Name)

	case actionCommand == "применить":

		if len(strSlice) < 3 {

			return "не указан предмет для применения действия"

		}

		applyItem := items[strSlice[1]]

		if !slices.Contains(applyItem.ApplyItems, strSlice[2]) {

			return "не к чему применить"
		}

		if !gotItem(p.PlayerItems, item.Name) {

			return fmt.Sprintf("нет предмета в инвентаре - %s", item.Name)

		}

		street := Places["улица"]
		street.Closed = false

		return "дверь открыта"

	}

	return "неизвестная команда"

}

func (p *Place) removeItem(item Item) {

	for i, posItem := range p.ChairItems {

		if posItem.Name == item.Name {

			p.ChairItems = append(p.ChairItems[:i], p.ChairItems[i+1:]...)

			return

		}
	}

	for i, posItem := range p.TableItems {

		if posItem.Name == item.Name {

			p.TableItems = append(p.TableItems[:i], p.TableItems[i+1:]...)

			return

		}
	}

}

func joinNames(items []Item) string {

	slice := make([]string, len(items))

	for idx, item := range items {

		slice[idx] = item.Name
	}

	result := strings.Join(slice, ", ")

	return result

}

func gotItem(items []Item, itemname string) bool {

	for _, item := range items {

		if itemname == item.Name {

			return true
		}
	}

	return false
}
