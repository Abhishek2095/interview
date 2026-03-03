we are creating a spliwtwise type app where users can add and share the expense among required members.
as part of it we are creating following entities.
User {<base model>, name, email}
Group {<base model>, name, members<[]string(userIDs)>}
    - concurrency check during update
Transaction {<base model>, group ID, userID(who created not necessary who paid this), amount(int64 in paisa), splitWay}
    - concurrency check during txn update
Splits {<base model>, Transaaction ID, userID, amount, type(credit/debit)}

crud on user, group and transaction APIs.

Splits is part of transaction itself as it has no independent existence for now.
splitWay will decide split method for amount(equal, specific split, percentage)

we will orchestrate adding a transaction from an additional internal/app package which will communicate to see if user and group are correct and then create transaction. it will work via minimal interfaces for each domain.
