# Exercise: Internal Transfers System with an HTTP Interface

## System Overview

Using Golang, develop an internal transfers application that facilitates financial transactions between accounts. This application should provide HTTP endpoints for:

- Submitting transaction details
- Querying account balances

A PostgreSQL database will be used to maintain transaction logs and account states.

## Assumptions

- Consider the currency is the same for all accounts.
- No need to implement authentication (authn) or authorization (authz).

---

## API Specifications

### Account Creation Endpoint (POST)

Implement an endpoint `/accounts` that accepts a JSON-formatted account ID and account initial balance.

#### Example Request Body

```json
{
  "account_id": 123,
  "initial_balance": "100.23344"
}
```

#### Expected Response

Either:

- An error response, or
- An empty response indicating success

---

### Account Query Endpoint (GET)

Implement an endpoint:

`/accounts/{account_id}`

that returns the account and its balance in JSON format.

#### Example Response

```json
{
  "account_id": 123,
  "balance": "100.23344"
}
```

---

### Transaction Submission Endpoint (POST)

Implement an endpoint `/transactions` that accepts JSON-formatted transaction details, including:

- Source account ID
- Destination account ID
- Transaction amount

The system should process these transactions and update account balances in the database.

#### Example Request Body

```json
{
  "source_account_id": 123,
  "destination_account_id": 456,
  "amount": "100.12345"
}
```

---

## Technical and Coding Requirements

1. Adherence to clean code principles is crucial, ensuring the code is readable, maintainable, and well-documented.
2. The system must maintain data integrity and consistency when processing transactions.
3. Implement error handling for various scenarios, including:
   - Transaction processing failures
   - Invalid input data

---

## Deliverables

Provide a public Git repository containing all necessary information to run the application.

The repository should include a `README` with:

1. Instructions to install, set up, and run the application.
2. Assumptions made during implementation.

### Important

- Do **not** mention the company name.
- Do **not** include the exercise description in the public repository.

---

## Evaluation Criteria

### Functionality

- Correct implementation of HTTP endpoints for:
  - Transaction submission
  - Balance queries

### Performance and Correctness

- Ability to accurately and efficiently process transactions.
- Ability to provide up-to-date account balances.

### Code Quality

- Organization and structure
- Documentation
- Testing
- Adherence to best practices
