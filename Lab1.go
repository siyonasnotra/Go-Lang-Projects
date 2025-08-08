package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Constants
const taxRate = 0.07 // 7% tax

// Product struct represents an item in the cart
type Product struct {
	Name     string
	Price    float64
	Quantity int
}

// ShoppingCart struct holds a slice of products
type ShoppingCart struct {
	Items []Product
}

// Function to read user input and trim spaces
func getInput(prompt string) string {
	var input string
	fmt.Print(prompt)
	fmt.Scanln(&input)
	return strings.TrimSpace(input)
}

// Function to validate product name
func validateProductName(name string) error {
	if len(name) < 2 {
		return errors.New("❌ Product name must be at least 2 characters long")
	}
	return nil
}

// Function to validate product price
func validateProductPrice(price string) (float64, error) {
	val, err := strconv.ParseFloat(price, 64)
	if err != nil || val <= 0 {
		return 0, errors.New("❌ Enter a valid price greater than zero")
	}
	return val, nil
}

// Function to validate product quantity
func validateProductQuantity(quantity string) (int, error) {
	val, err := strconv.Atoi(quantity)
	if err != nil || val <= 0 {
		return 0, errors.New("❌ Enter a valid quantity greater than zero")
	}
	return val, nil
}

// Function to add a product to the cart
func addProductToCart(cart *ShoppingCart) {
	var name string
	var price float64
	var quantity int
	var err error

	// Get and validate product name
	for {
		name = getInput("Enter product name: ")
		if err = validateProductName(name); err == nil {
			break
		}
		fmt.Println(err)
	}

	// Get and validate product price
	for {
		priceInput := getInput("Enter product price: ")
		if price, err = validateProductPrice(priceInput); err == nil {
			break
		}
		fmt.Println(err)
	}

	// Get and validate product quantity
	for {
		quantityInput := getInput("Enter product quantity: ")
		if quantity, err = validateProductQuantity(quantityInput); err == nil {
			break
		}
		fmt.Println(err)
	}

	// Add product to the cart
	product := Product{Name: name, Price: price, Quantity: quantity}
	cart.Items = append(cart.Items, product)
	fmt.Println("✅ Product added to cart successfully!\n")
}

// Function to display the cart
func printCart(cart ShoppingCart) {
	if len(cart.Items) == 0 {
		fmt.Println("🛒 Your cart is empty.\n")
		return
	}

	fmt.Println("\n🛍️ Your Cart:")
	for i, item := range cart.Items {
		fmt.Printf("%d. %s - Price: Rs.%.2f | Quantity: %d\n", i+1, item.Name, item.Price, item.Quantity)
	}
}

// Function to calculate the total price
func calculateTotal(cart ShoppingCart) float64 {
	var total float64
	for _, item := range cart.Items {
		total += item.Price * float64(item.Quantity)
	}
	return total
}

// Function to apply discounts
func applyDiscount(cart ShoppingCart) float64 {
	total := calculateTotal(cart)

	if total > 1000 {
		fmt.Println("🎉 10% discount applied! (Total is greater than Rs. 1000)")
		return total * 0.90 // 10% discount
	} else if total > 500 {
		fmt.Println("🎉 5% discount applied! (Total is greater than Rs. 500)")
		return total * 0.95 // 5% discount
	}

	fmt.Println("No discount applied.")
	return total
}

// Function to handle checkout
func checkout(cart ShoppingCart) {
	if len(cart.Items) == 0 {
		fmt.Println("⚠️ Cart is empty. Add products before checkout.\n")
		return
	}

	total := applyDiscount(cart)
	tax := total * taxRate
	finalAmount := total + tax

	fmt.Printf("\n🛒 Final Amount (including %.2f%% tax): Rs.%.2f\n", taxRate*100, finalAmount)
	fmt.Println("✅ Checkout complete. Thank you for shopping!\n")
}

// Function to remove product from the cart
func removeProductFromCart(cart *ShoppingCart) {
	if len(cart.Items) == 0 {
		fmt.Println("⚠️ Your cart is empty. No product to remove.")
		return
	}

	printCart(*cart)

	fmt.Print("Enter the product number to remove: ")
	var index int
	fmt.Scanln(&index)

	if index < 1 || index > len(cart.Items) {
		fmt.Println("❌ Invalid product number.")
		return
	}

	// Remove the product from the cart
	cart.Items = append(cart.Items[:index-1], cart.Items[index:]...)
	fmt.Println("✅ Product removed from cart.")
}

// Function to clear all products from the cart
func clearCart(cart *ShoppingCart) {
	cart.Items = nil
	fmt.Println("✅ All products cleared from cart.")
}

// Function to get a valid menu choice
func getMenuChoice() int {
	for {
		choiceStr := getInput("\nChoose an option: ")
		choice, err := strconv.Atoi(choiceStr)
		if err != nil || choice < 1 || choice > 5 {
			fmt.Println("❌ Invalid choice. Please enter a valid option (1-5).")
			continue
		}
		return choice
	}
}

// Main function
func main() {
	var cart ShoppingCart

	for {
		// Display the cart before showing the menu
		printCart(cart)

		// Menu options
		fmt.Println("\n📌 Menu:")
		fmt.Println("1️⃣ Add Product")
		fmt.Println("2️⃣ Checkout")
		fmt.Println("3️⃣ Remove Product")
		fmt.Println("4️⃣ Clear Cart")
		fmt.Println("5️⃣ Exit")

		choice := getMenuChoice()

		// Handling user choice
		switch choice {
		case 1:
			addProductToCart(&cart)
		case 2:
			checkout(cart)
		case 3:
			removeProductFromCart(&cart)
		case 4:
			clearCart(&cart)
		case 5:
			fmt.Println("👋 Exiting the system. Goodbye!")
			return
		}
	}
}
