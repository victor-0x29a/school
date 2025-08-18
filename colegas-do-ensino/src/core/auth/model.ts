import { RegisterUserDto, RegisterUserPayloadRequest } from "../types/auth.types";

export const AuthModel = {
    toExternal: (data: RegisterUserDto): RegisterUserPayloadRequest => {
        return {
            date_birth: data.dateBirth,
            email: data.email,
            name: data.name,
            password: data.password,
            role: data.role
        }
    }
}