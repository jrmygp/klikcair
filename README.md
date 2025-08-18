# Simple E-Wallet API

This is a e-wallet API built with Go. It provides endpoints to create users, deposit and withdraw money, and check balances including the last 5 transactions.

---

## 🚀 Getting Started

### Run the Application

To start the application, simply run:

1. go run main.go

2. create a user via :
   api url : /api/v1/users
   method: POST
   body : {
   "username" : string,
   "balance" : number
   }

3. make a deposit via :
   api url : /api/v1/deposit
   method : POST
   body : {
   "amount" : number,
   "userId" : string
   }

4. withdray from your wallet via :
   api url : /api/v1/withdraw
   method : POST
   body : {
   "amount" : number,
   "userId" : string
   }

5. balance inquiry via :
   api url : /api/v1/inquiry/:id
   method : GET
   query parameter : userId
   this api will also show last 5 transactions you made and its amount.

All necessary APIs are inside config > router.go file
If you have any problem running the app please feel free to contact me anytime.

Jeremy Gerald Puglisi
