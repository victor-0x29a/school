import { ErrorHandler } from "../handlers";
import { createService } from "../service";
import { RegisterUserDto, RegisterUserPayloadRequest } from "../types/auth.types";
import { AuthModel } from "./model";

const authService = createService('users')

const registerUser = (payload: RegisterUserDto) => {
    return authService.post('/create', AuthModel.toExternal(payload), {
        headers: {
            "Content-Type": "application/json"
        }
    }).catch(ErrorHandler('Tente novamente mais tarde'))
}

export {
    registerUser
}