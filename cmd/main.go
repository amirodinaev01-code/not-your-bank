package main


import(
	"fmt"
	"cmd/internal/domain"
	"cmd/internal/repository"
	"cmd/internal/service"
)

func main() {
    repo := repository.NewMemoryRepository()
    svc := service.NewWalletService(repo)

    user1 := &domain.Wallet{ID: "1", Owner: "Alisher", Balance: 500.0}
    user2 := &domain.Wallet{ID: "2", Owner: "Humo", Balance: 100.0}

    repo.Update(user1)
    repo.Update(user2)

    fmt.Println("До перевода:")
    fmt.Printf("%s: %.2f, %s: %.2f\n", user1.Owner, user1.Balance, user2.Owner, user2.Balance)

    err := svc.Transfer("1", "2", 200.0)
    if err != nil {
        fmt.Println("Ошибка:", err)
        return
    }

    fmt.Println("\nПосле перевода:")

	fmt.Printf("%s: %.2f, %s: %.2f\n", user1.Owner, user1.Balance, user2.Owner, user2.Balance)
}