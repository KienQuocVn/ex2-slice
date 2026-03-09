package menu

import "fmt"

type MenuManager struct {
	items  []MenuItem
	nextID int
}

func NewMenuManager() *MenuManager {
	return &MenuManager{
		items:  []MenuItem{},
		nextID: 1,
	}
}

func (m *MenuManager) Add(name string, price float64, category string) error {
	if name == "" {
		return fmt.Errorf("ten mon khong duoc de trong")
	}
	if price <= 0 {
		return fmt.Errorf("gia tien phai lon hon 0")
	}

	newItem := MenuItem{
		ID:       m.nextID,
		Name:     name,
		Price:    price,
		Category: category,
	}

	m.items = append(m.items, newItem)
	m.nextID++
	fmt.Printf("Da them mon: [%s] - %.0f VND\n", name, price)
	return nil
}

func (m *MenuManager) Delete(id int) error {
	index := m.findIndexByID(id)
	if index == -1 {
		return fmt.Errorf("khong tim thay mon co ID = %d", id)
	}

	deletedName := m.items[index].Name
	m.items = append(m.items[:index], m.items[index+1:]...)
	fmt.Printf("Da xoa mon: [%s]\n", deletedName)
	return nil
}

func (m *MenuManager) Update(id int, name string, price float64, category string) error {
	index := m.findIndexByID(id)
	if index == -1 {
		return fmt.Errorf("khong tim thay mon co ID = %d", id)
	}
	if name == "" {
		return fmt.Errorf("ten mon khong duoc de trong")
	}
	if price <= 0 {
		return fmt.Errorf("gia tien phai lon hon 0")
	}

	m.items[index].Name = name
	m.items[index].Price = price
	m.items[index].Category = category
	fmt.Printf("Da cap nhat mon ID %d: [%s] - %.0f VND\n", id, name, price)
	return nil
}

func (m *MenuManager) DisplayAll() {
	fmt.Println("\n------------------------------------------------------------")
	fmt.Println("                   MENU QUAN CAFE                          ")
	fmt.Println("------------------------------------------------------------")
	fmt.Printf("| %-2s | %-20s | %-13s | %-12s |\n", "ID", "Ten Mon", "Gia (VND)", "Danh Muc")
	fmt.Println("------------------------------------------------------------")

	if len(m.items) == 0 {
		fmt.Println("| Chua co mon nao trong menu                               |")
	}

	for _, item := range m.items {
		fmt.Printf("| %-2d | %-20s | %13.0f | %-12s |\n",
			item.ID, item.Name, item.Price, item.Category)
	}

	fmt.Println("------------------------------------------------------------")
	fmt.Printf("Tong: %d mon\n\n", len(m.items))
}

func (m *MenuManager) findIndexByID(id int) int {
	for i, item := range m.items {
		if item.ID == id {
			return i
		}
	}
	return -1
}