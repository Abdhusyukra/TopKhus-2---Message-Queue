# 1
Create a docs/counter_system.md file for the project 'High-Performance Mobile Counter System (Go + RabbitMQ)'.
Background: This system manages high-frequency mobile top-up transactions. It uses a message-driven architecture to ensure the API remains responsive while tasks are processed in the background.
Author Identity: [Name: Mutiara Febrianti Rukmana], [NIM: 2311081026], [Date: March 30, 2026].
Scope & Key Features: The system is split into two modules:
Publisher (API): Accepts top-up requests and publishes them to RabbitMQ.
Consumer (Worker): Processes tasks from the queue:
a) Transaction Processing: Validating and finalizing top-ups.
b) Notification Service: Simulating SMS/WA alerts for successful transactions.
c) Audit Logging: Generating transaction reports asynchronously.

# 2
Based on docs/counter_system.md, generate docs/architecture.md.
Architecture Rules:
Tech Stack: Go (Golang) and RabbitMQ.
Pattern: Publisher-Subscriber pattern with a Message Broker.
Structure: Follow Clean Architecture (cmd/api for Publisher, cmd/worker for Consumer).
Reference Style: Similar to github clone in my folder but adapted for Go and RabbitMQ.
Routing: Use a Direct Exchange with 3 Routing Keys: counter.topup, counter.notify, and counter.report.

# 3
Create an agent/agent-rules.md file. You act as a Senior Golang Developer.
Mandatory Rules:
Publisher must use Controller → Service pattern.
Consumer must be modular: Separate handlers for Top-up, Notification, and Reporting.
Manage RabbitMQ connections with auto-reconnect logic to prevent crashes.
Use JSON for message payloads.
Add professional comments to document every technical decision.
All code headers must include: Author: Mutiara Febrianti Rukmana, NIM: 2311081026, Date: March 30, 2026.

# 4
Create workflows/implement-rabbitmq.md for the integration flow:
Exchange & Queue Setup: Define counter_exchange (Direct) and its bindings.
Publisher Logic: Create a centralized function to push transaction data to the appropriate routing key.
Consumer Logic: Implement a worker daemon that listens to the queue and routes messages to the correct handler using a switch-case or router pattern.

# 5
Generate the full Golang source code based on the previous documents.
Folder Structure:
publisher/: Contains API endpoints and RabbitMQ publishing logic.
consumer/: Contains the worker daemon and handlers for Top-up, Notification, and Reports.
domain/: Shared structs and interfaces.
main.go: Entry points for both modules.
Functionality: When a top-up request hits the API, it should immediately return 'Pending' to the user and push the data to RabbitMQ. The Consumer will then pick it up and log 'Transaction Successful'.
Use my identity in every file header: [Author: Mutiara Febrianti Rukmana], [NIM: 2311081026], [Date: March 30, 2026].

# 6
I have 12 errors (red marks) in my project. Most of them are import errors or 'undefined' errors.
Please check my go.mod and ensure all import paths in every file match the module name.
My current module name is notification_consumer
Fix any 'undefined' functions in main.go, publisher, or consumer.
Ensure the RabbitMQ connection string is correct for a local Docker setup.
After fixing, provide a curl command or a test script so I can verify if the Publisher successfully sends a message and the Consumer receives it.
Please update all the affected files for me.