module github.com/ManuelGarreRos/GoYujinPkg

go 1.21

require (
    // Core - no dependencies needed
)

// Optional dependencies for middleware support
// Users only need to import these if using specific middleware
require (
    github.com/gin-gonic/gin v1.9.1 // indirect
    github.com/labstack/echo/v4 v4.11.3 // indirect
    github.com/go-chi/chi/v5 v5.0.10 // indirect
)