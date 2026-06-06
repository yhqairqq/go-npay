namespace go user

struct User {
    1: i64 id
    2: string name
    3: string email
    4: i64 created_at
}

struct CreateUserRequest {
    1: string name
    2: string email
}

struct CreateUserResponse {
    1: User user
}

struct GetUserRequest {
    1: i64 id
}

struct GetUserResponse {
    1: User user
}

struct ListUsersRequest {}

struct ListUsersResponse {
    1: list<User> users
}

service UserService {
    CreateUserResponse CreateUser(1: CreateUserRequest req)
    GetUserResponse GetUser(1: GetUserRequest req)
    ListUsersResponse ListUsers(1: ListUsersRequest req)
}
