# key value store service 1

key is string, value is json

I will use sqlite to store with table schema key text , value text no null
key will be primary key and value will store stringified json


// items apis
get
put
delete
size (count of keys)

heart beat service for communication between replicas ( for raft consensus)

synchronization using rsync

service 2 to stop key value pair service on api call and create a timeout to start it again after 10 seconds

## planned architecture
```
kv-store/
├── cmd/
│   └── server/
│       └── main.go                  # Entry point, wires everything together
│
├── internal/
│   ├── api/
│   │   ├── handler.go               # HTTP handlers (GET, PUT, DELETE, SIZE)
│   │   ├── handler_test.go
│   │   ├── middleware.go            # Logging, recovery, auth middleware
│   │   └── router.go                # Route registration
│   │
│   ├── service/
│   │   ├── kv_service.go            # Business logic, validation
│   │   └── kv_service_test.go
│   │
│   ├── store/
│   │   ├── store.go                 # KeyValueStore interface definition
│   │   │
│   │   ├── memory/
│   │   │   ├── memory_store.go      # In-memory implementation (sync.Map or map+RWMutex)
│   │   │   └── memory_store_test.go
│   │   │
│   │   ├── sqlite/
│   │   │   ├── sqlite_store.go      # SQLite/WAL implementation (modernc.org/sqlite)
│   │   │   └── sqlite_store_test.go
│   │   │
│   │   └── file/
│   │       ├── file_store.go        # Flat-file implementation
│   │       └── file_store_test.go
│   │
│   └── config/
│       └── config.go                # Config struct, loaded from env/flags
│
├── pkg/
│   └── apierror/
│       └── apierror.go              # Shared API error types
│
├── go.mod
├── go.sum
├── Makefile
└── README.md
```