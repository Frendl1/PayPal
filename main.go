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
	Refound(amount float64)
}

type OzonCard struct{
	balance float64
	cashback float64
}

func (o *OzonCard) Pay(amount float64){
	o.cashback = amount*0.2
	if o.balance >= amount{
		o.balance -= amount
		fmt.Printf("[OzonCard] Оплата -%.2f прошла (кэшбек +%.2f)\n", amount, o.cashback)
		o.balance += o.cashback
	}else{
		fmt.Println("[OzonCard] Недостаточно средств")
	}
}

func( o *OzonCard) Balance()float64{
	return o.balance
}

func(o *OzonCard) Refound(amount float64){
	o.balance += amount
	o.balance -= o.cashback
	fmt.Printf("[PayPal] Деньги начислены вам на карту +%.2f. Кэшебэк списан -%.2f\n", amount, o.cashback)

}


type PayPal struct{
	balance float64

}

func (p *PayPal) Pay(amount float64){
	com:=amount*0.5
	total:=amount+com
	if p.balance >= total { 
		p.balance -= total
		fmt.Printf("[PayPal] Оплата -%.2f прошла (комиссия -%.2f)\n", amount, com)
	}else{
		fmt.Println("[PayPal] Недостаточно средств")
	}
}

func (p *PayPal) Refound(amount float64){
	p.balance += amount
	fmt.Printf("[PayPal] Деньги начислены вам на карту +%.2f\n", amount)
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
		fmt.Printf("[Card] Оплата -%.2f прошла\n", amount)
	} else {
		fmt.Println("[Card] Недостаточно средств!")
	}
}

func (c *Card) Refound(amount float64){
	c.balance += amount
	fmt.Printf("[Card] Деньги начислены вам на карту +%.2f\n", amount)
}

func (c *Card) Balance() float64 {
	return c.balance
}

func Checkout(provider PaymentProvider, amount float64){
	provider.Pay(amount)
	fmt.Printf("Деньги списались, остаток на счёте %.2f\n\n", provider.Balance())

}

func RefoundMoney(provider PaymentProvider, amount float64){
	provider.Refound(amount)
	fmt.Printf("Деньги начислены вам на карту, ваш баланс: %.2f]\n\n", provider.Balance())
}

func main(){
	ozon := &OzonCard{balance: 500}
	card := &Card{balance: 1000}
	paypal := &PayPal{balance: 1000}
	Checkout(card,100)
	Checkout(paypal,100)
	RefoundMoney(paypal, 150)
	RefoundMoney(card, 50)
	Checkout(ozon, 50)
	RefoundMoney(ozon, 50)
}