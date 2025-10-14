package cli

import (
	"context"
	"fmt"
	"gamestore/internal/domain"
	"gamestore/internal/usecase"
	"os"
	"strconv"
	"time"

	"github.com/manifoldco/promptui"
)

type AppCLI struct {
	UserSvc     *usecase.UserService
	CatSvc      *usecase.CategoryService
	GameSvc     *usecase.GameService
	OrderSvc    *usecase.OrderService
	CurrentUser *domain.User
}

func (c *AppCLI) Run() {
	c.authFlow()

	for {
		menu := promptui.Select{
			Label: "Main Menu",
			Items: []string{"List Games", "Buy Game", "My Orders", "Admin: Categories", "Admin: Games", "Exit"},
		}
		_, choice, _ := menu.Run()

		switch choice {
		case "List Games":
			c.listGames()
		case "Buy Games":
			c.buyGame()
		case "My Orders":
			c.myOrders()
		case "Admin: Categories":
			c.manageCategories()
		case "Admin: Games":
			c.manageGames()
		case "Exit":
			fmt.Println("Goodbye")
			os.Exit(0)
		}
	}
}

func (c *AppCLI) authFlow() {
	sel := promptui.Select{
		Label: "Auth",
		Items: []string{
			"Login",
			"Register",
		},
	}
	_, act, _ := sel.Run()

	emailPrompt := promptui.Prompt{
		Label: "Email",
	}
	email, _ := emailPrompt.Run()

	passwordPrompt := promptui.Prompt{
		Label: "Password",
		Mask:  '*',
	}
	pass, _ := passwordPrompt.Run()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if act == "Register" {
		namePrompt := promptui.Prompt{
			Label: "Full Name",
		}
		name, _ := namePrompt.Run()

		u, err := c.UserSvc.Register(ctx, email, pass, name)
		if err != nil {
			fmt.Println("Register failed: ", err)
			os.Exit(1)
		}
		c.CurrentUser = u
	} else {
		u, err := c.UserSvc.Authenticate(ctx, email, pass)
		if err != nil {
			fmt.Println("Login failed: ", err)
			os.Exit(1)
		}
		c.CurrentUser = u
	}

	fmt.Printf("Welcome, %s \n", c.CurrentUser.FullName)
}

func (c *AppCLI) listGames() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	games, err := c.GameSvc.List(ctx, 100, 0)
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}

	for _, g := range games {
		fmt.Printf("[%d] %s | Rp%.2f | Stock %d\n", g.ID, g.Title, g.Price, g.Stock)
	}
}

func (c *AppCLI) buyGame() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	games, err := c.GameSvc.List(ctx, 100, 0)
	if err != nil || len(games) == 0 {
		fmt.Println("No games")
		return
	}

	items := make([]string, len(games))
	for i, g := range games {
		items[i] = fmt.Sprintf("%d - %s (Rp%.2f, Stock %d)", g.ID, g.Title, g.Price, g.Stock)
	}

	sel := promptui.Select{
		Label: "Select Game",
		Items: items,
	}
	idx, _, _ := sel.Run()
	game := games[idx]

	qPrompt := promptui.Prompt{
		Label: "Quantity",
	}
	qStr, _ := qPrompt.Run()
	qty, _ := strconv.Atoi(qStr)
	if qty <= 0 {
		fmt.Println("Invalid Quantity")
		return
	}

	method := "VA"
	orderID, err := c.OrderSvc.CreateOrderAndPay(ctx, c.CurrentUser.ID, []usecase.OrderItemInput{{GameID: game.ID, Quantity: qty}}, true, method)
	if err != nil {
		fmt.Println("Purchase failed: ", err)
		return
	}

	fmt.Println("Purchase Success. OrderID: ", orderID)

}

func (c *AppCLI) myOrders() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	orders, err := c.OrderSvc.Orders.List(ctx, 100, 0)
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}

	for _, o := range orders {
		if o.UserID != c.CurrentUser.ID {
			continue
		}
		fmt.Printf("#%d | %s | Total Rp.%.2f \n", o.ID, o.Status, o.TotalAmount)
	}
}

func (c *AppCLI) manageCategories() {
	menu := promptui.Select{
		Label: "Categories",
		Items: []string{"List", "Create", "Update", "Delete", "Back"},
	}
	_, choice, _ := menu.Run()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	switch choice {
	case "List":
		cs, err := c.CatSvc.List(ctx, 100, 0)
		if err != nil {
			fmt.Println("Error: ", err)
			return
		}

		for _, x := range cs {
			fmt.Printf("[%d] %s %s \n", x.ID, x.Name, x.Slug)
		}
	case "Create":
		namePrompt := promptui.Prompt{Label: "Name"}
		n, _ := namePrompt.Run()
		slugPrompt := promptui.Prompt{Label: "Slug"}
		s, _ := slugPrompt.Run()
		descriptionPrompt := promptui.Prompt{Label: "Description"}
		d, _ := descriptionPrompt.Run()

		_, err := c.CatSvc.Create(ctx, &domain.Category{
			Name:        n,
			Slug:        s,
			Description: d,
		})
		if err != nil {
			fmt.Println("Error: ", err)
		}
	case "Update":
		idPrompt := promptui.Prompt{Label: "ID"}
		idStr, _ := idPrompt.Run()
		id, _ := strconv.ParseInt(idStr, 10, 64)

		cat, err := c.CatSvc.GetByID(ctx, id)
		if err != nil {
			fmt.Println("Error: ", err)
			return
		}

		namePrompt := promptui.Prompt{
			Label:   "Name",
			Default: cat.Name,
		}
		n, _ := namePrompt.Run()
		slugPrompt := promptui.Prompt{
			Label:   "Slug",
			Default: cat.Slug,
		}
		s, _ := slugPrompt.Run()
		descriptionPrompt := promptui.Prompt{
			Label:   "Description",
			Default: cat.Description,
		}
		d, _ := descriptionPrompt.Run()

		cat.Name, cat.Slug, cat.Description = n, s, d
		if err := c.CatSvc.Update(ctx, cat); err != nil {
			fmt.Println("Error: ", err)
		}
	case "Delete":
		idPrompt := promptui.Prompt{Label: "ID"}
		idStr, _ := idPrompt.Run()
		id, _ := strconv.ParseInt(idStr, 10, 64)

		if err := c.CatSvc.Delete(ctx, id); err != nil {
			fmt.Println("Error: ", err)
		}
	}
}

func (c *AppCLI) manageGames() {
	menu := promptui.Select{Label: "Games", Items: []string{"List", "Create", "Update", "Delete", "Back"}}
	_, choice, _ := menu.Run()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	switch choice {
	case "List":
		gs, err := c.GameSvc.List(ctx, 100, 0)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		for _, g := range gs {
			fmt.Printf("[%d] %s | Rp%.2f | SKU %s | Cat %d | Stock %d\n", g.ID, g.Title, g.Price, g.SKU, g.CategoryID, g.Stock)
		}
	case "Create":
		titlePrompt := promptui.Prompt{Label: "Title"}
		title, _ := titlePrompt.Run()

		pricePrompt := promptui.Prompt{Label: "Price"}
		priceStr, _ := pricePrompt.Run()
		price, _ := strconv.ParseFloat(priceStr, 64)

		skuPrompt := promptui.Prompt{Label: "SKU"}
		sku, _ := skuPrompt.Run()

		catPrompt := promptui.Prompt{Label: "CategoryID"}
		catStr, _ := catPrompt.Run()
		catID, _ := strconv.ParseInt(catStr, 10, 64)

		stockPrompt := promptui.Prompt{Label: "Stock"}
		stockStr, _ := stockPrompt.Run()
		stock, _ := strconv.Atoi(stockStr)

		pegiPrompt := promptui.Prompt{Label: "PEGI"}
		pegi, _ := pegiPrompt.Run()

		_, err := c.GameSvc.Create(ctx, &domain.Game{Title: title, Price: price, SKU: sku, CategoryID: catID, Stock: stock, PegiRating: pegi})
		if err != nil {
			fmt.Println("Error:", err)
		}
	case "Update":
		idPrompt := promptui.Prompt{Label: "ID"}
		idStr, _ := idPrompt.Run()
		id, _ := strconv.ParseInt(idStr, 10, 64)

		g, err := c.GameSvc.GetByID(ctx, id)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}

		titlePrompt := promptui.Prompt{
			Label:   "Title",
			Default: g.Title,
		}
		title, _ := titlePrompt.Run()

		pricePrompt := promptui.Prompt{
			Label:   "Price",
			Default: fmt.Sprintf("%.2f", g.Price),
		}
		priceStr, _ := pricePrompt.Run()
		price, _ := strconv.ParseFloat(priceStr, 64)

		skuPrompt := promptui.Prompt{
			Label:   "SKU",
			Default: g.SKU,
		}
		sku, _ := skuPrompt.Run()

		catPrompt := promptui.Prompt{
			Label:   "CategoryID",
			Default: fmt.Sprintf("%d", g.CategoryID),
		}
		catStr, _ := catPrompt.Run()
		catID, _ := strconv.ParseInt(catStr, 10, 64)

		stockPrompt := promptui.Prompt{
			Label:   "Stock",
			Default: fmt.Sprintf("%d", g.Stock),
		}
		stockStr, _ := stockPrompt.Run()
		stock, _ := strconv.Atoi(stockStr)

		pegiPrompt := promptui.Prompt{
			Label:   "PEGI",
			Default: g.PegiRating,
		}
		pegi, _ := pegiPrompt.Run()

		g.Title, g.Price, g.SKU, g.CategoryID, g.Stock, g.PegiRating = title, price, sku, catID, stock, pegi
		if err := c.GameSvc.Update(ctx, g); err != nil {
			fmt.Println("Error:", err)
		}
	case "Delete":
		idPrompt := promptui.Prompt{Label: "ID"}
		idStr, _ := idPrompt.Run()
		id, _ := strconv.ParseInt(idStr, 10, 64)

		if err := c.GameSvc.Delete(ctx, id); err != nil {
			fmt.Println("Error:", err)
		}
	}
}
