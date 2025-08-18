import { AxiosError } from "axios";

export const ErrorHandler = (defaultErrorMessage: string) => (error: AxiosError) => {
    console.warn(error)

    return defaultErrorMessage
}