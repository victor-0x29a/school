import { Role } from "./user.types"

export interface RegisterUserPayloadRequest {
    name: string
    email: string
    password: string
    date_birth: string
    role: Role
}

export interface RegisterUserDto {
    name: string
    email: string
    password: string
    dateBirth: string
    role: Role
}