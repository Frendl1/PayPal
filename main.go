package main

import "fmt"

/*
1) Создай интерфейс PaymentProvider с методом Pay(amount float64) string.
2) Реализуй два провайдера:

		PayPal (возвращает "Оплата через PayPal: <сумма>")

		Stripe (возвращает "Оплата через Stripe: <сумма>")

3) Сделай функцию Checkout(provider PaymentProvider, amount float64) и протестируй её с разными реализациями.
*/

type PaymentProvider interface{
	Pay(amount float64) 
	Balance() float64 
}

type PayPal struct{
	balance float64

}

func (p *PayPal) Pay(amount float64){
	com:=amount*0.5
	total:=amount+com
	if p.balance >= total { 
		p.balance -= total
		fmt.Printf("[PayPal] Оплата %.2f прошла (комиссия %.2f)\n", amount, com)
	}else{
		fmt.Println("[PayPal] Недостаточно средств")
	}
}

func (p *PayPal) Balance() float64{
	return p.balance
}


type Card struct{
	balance float64 
}

func (c *Card) Pay(amount float64) {
	if c.balance >= amount {
		c.balance -= amount
		fmt.Printf("[Card] Оплата %.2f прошла\n", amount)
	} else {
		fmt.Println("[Card] Недостаточно средств!")
	}
}

func (c *Card) Balance() float64 {
	return c.balance
}

func Checkout(provider PaymentProvider, amount float64){
	provider.Pay(amount)
	fmt.Printf("Деньги списались, остаток на счёте %.2f\n\n", provider.Balance())

}

func main(){
	card := &Card{balance: 1000}
	paypal := &PayPal{balance: 1000}
	Checkout(card,100)
	Checkout(paypal,100)
}