# DbAdmin

**DbAdmin** is an interactive command-line tool for managing database users and privileges with fine-grained control. It’s built with Go and designed for DevOps engineers, DBAs, and developers who need a fast, secure, and scriptable interface for handling database access or those who are too lazy to run SQL queries 😅😅😅.

## Features

- ✅ Create and delete users and roles (`add`, `remove`)
- 🔒 Grant readonly or read/write privileges (`grant --privilege readonly|readwrite`)
- 🚫 Revoke all privileges or roles from a user (`revoke`)
- 🎭 Assign roles to users (`grant --role <role>`)
- 🧵 Interactive CLI mode with prompt-based input
- 🔍 Query user or table privileges (`query`)
- 📋 List database users, roles, and databases (`list --type users|roles|databases`)
- 🎯 Restrict access to a single database (`grant --restrict`)
- 🛡 Cryptographically secure password generation and validation

## Installation

```bash
   git clone https://github.com/gentcod/dbadmin.git
   cd dbadmin
   make build
```

## Usage

```bash
   dbadmin -d postgres -D postgres://user:password@hostname:port/db_name
```

### Interactive Commands

- **Add User / Role:**
  - `add --type user --name alice --password strongpass123`
  - `add --type user --name bob` *(prompts interactively to auto-generate or enter a password)*
  - `add --type role --name developers` *(prompts interactively for role attributes: `login`, `connlimit=5`, `superadmin`, `createrole`, `createdb`)*
- **Grant Privileges / Assign Roles / Restrict Database Access:**
  - `grant --name alice --database main_db --privilege readonly`
  - `grant --name bob --database main_db --privilege readwrite --restrict`
  - `grant --name alice --role developers`
- **Revoke Privileges / Roles:**
  - `revoke --name alice --database main_db`
  - `revoke --name alice --role developers`
- **Query Privileges:**
  - `query --name alice`
- **List Resources:**
  - `list --type users`
  - `list --type roles`
  - `list --type databases`
- **Remove User / Role:**
  - `remove --type user --name alice`
  - `remove --type role --name developers`

> NB: Connected database user should be a user with superadmin authorization.
