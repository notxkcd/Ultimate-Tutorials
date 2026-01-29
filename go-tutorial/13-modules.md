# PHASE 13 — Project Structure & Modules

How you organize your code is as important as the code itself. Go has strong conventions that help keep projects manageable.

### Go Modules
The `go.mod` file defines your module's path and its dependencies.
```bash
go mod init github.com/username/projectname
```

### Folder Structure Conventions
- `/cmd`: Entry points (each subfolder is a separate binary).
- `/internal`: Code that is private to this project (other projects cannot import it).
- `/pkg`: Code that is safe for others to use (use this sparingly).
- `/api`: API definitions (Swagger, Protocol Buffers).
- `go.mod` and `go.sum`: Root of the project.

### Semantic Versioning
Go uses Git tags to track versions. 
- `v1.2.3`
- If you make a breaking change, you must increment the major version (e.g., `v2.0.0`) and update your module path to `.../v2`.

### Why does this exist?
Modules exist to make dependency management predictable. The `go.sum` file ensures that the code you downloaded today is the exact same code you downloaded yesterday (preventing supply-chain attacks).

### Why is it done this way?
Go uses "Semantic Import Paths." By including the version in the import path (`github.com/lib/v2`), Go allows a project to use two different versions of the same library simultaneously if necessary.

### Why does this matter in real systems?
Maintainability. A clear project structure makes it easy for a new developer to join the team and know exactly where to find the main function, the business logic, and the tests.

### Internal vs. Pkg
The `internal` folder is a unique Go feature. If you put code in `/internal`, the Go compiler **enforces** that only files within the same project can import it. This prevents you from accidentally creating "public APIs" that you have to support forever.
