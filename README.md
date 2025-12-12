A **social network** API with full **CRUD functionality**, **built in Golang, using MySQL and JWT** for authentication(Web App coming soon).

## Features -

User registration, login, and authentication with JWT
CRUD operations for users
CRUD operations for posts
Organized structure with controllers, repositories, and routes
Authentication and security middlewares

## Technologies -

Golang
MySQL
JWT for authentication
Postman for testing endpoints

## Project Structure -

.env
.gitignore
LICENSE
main.go
go.mod
go.sum
sql/
└─ sql.sql
src/
autenticacao/
token.go
validar.go
banco/
banco.go
config/
config.go
controllers/
login.go
publicacoes.go
usuarios.go
middlewares/
middlewares.go
modelos/
Publicacoes.go
Senha.go
usuario.go
repositorios/
publicacoes.go
usuarios.go
respostas/
respostas.go
router/
router.go
rotas/
login.go
publicacoes.go
rotas.go
usuarios.go
seguranca/
seguranca.go

## HOW TO RUN -

1. Clone the repository:

git clone https://github.com/PauloNovoadev/social-network-api-golang.git
cd social-network-api-golang

2. Install Dependencies:

go mod tidy

3. Configure MySQL database (create database and run sql/sql.sql)

4. Start the API:

go run main.go


## API Endpoints (Requests)

This API has 3 main routes:

usuarios – for user management (create, read, update, delete)

login – for user login and JWT authentication

publicacoes – for managing posts/publications

Users:

| Method | Endpoint                         | Description                        | Auth Required |
| ------ | -------------------------------- | ---------------------------------- | ------------- |
| POST   | `/usuarios`                      | Create a new user                  | No            |
| GET    | `/usuarios`                      | Get all users                      | Yes           |
| GET    | `/usuarios/{id}`                 | Get a user by ID                   | Yes           |
| PUT    | `/usuarios/{id}`                 | Update a user by ID                | Yes           |
| DELETE | `/usuarios/{id}`                 | Delete a user by ID                | Yes           |
| POST   | `/usuarios/{id}/seguir`          | Follow a user                      | Yes           |
| POST   | `/usuarios/{id}/parar-de-seguir` | Unfollow a user                    | Yes           |
| GET    | `/usuarios/{id}/seguidores`      | Get a user's followers             | Yes           |
| GET    | `/usuarios/{id}/seguindo`        | Get users that a user is following | Yes           |
| POST   | `/usuarios/{id}/atualizar-senha` | Update a user's password           | Yes           |

Posts/Publications:

| Method | Endpoint                                | Description                                   | Auth Required |
| ------ | --------------------------------------- | --------------------------------------------- | ------------- |
| POST   | `/publicacoes`                          | Create a new post/publication                 | Yes           |
| GET    | `/publicacoes`                          | Get all posts/publications                    | Yes           |
| GET    | `/publicacoes/{publicacaoId}`           | Get a post/publication by ID                  | Yes           |
| PUT    | `/publicacoes/{publicacaoId}`           | Update a post/publication by ID               | Yes           |
| DELETE | `/publicacoes/{publicacaoId}`           | Delete a post/publication by ID               | Yes           |
| GET    | `/usuarios/{usuarioId}/publicacoes`     | Get all posts/publications by a specific user | Yes           |
| POST   | `/publicacoes/{publicacaoId}/curtir`    | Like a post/publication                       | Yes           |
| POST   | `/publicacoes/{publicacaoId}/descurtir` | Unlike a post/publication                     | Yes           |

Login:

| Method | Endpoint                                | Description                                   | Auth Required |
| ------ | --------------------------------------- | --------------------------------------------- | ------------- |
| POST   | `/login`                                | User login and JWT authentication             | No            |


Enviroment Variables:

create a ".env" file in the root of the project with these variables:

DB_USUARIO=your_database_user
DB_SENHA=your_database_password
DB_BANCO=rede_social

API_PORTA=5000

SECRET_KEY=your_secret_jwt_key


## LICENSE:

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
