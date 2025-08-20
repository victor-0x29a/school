import { Axios } from "axios"

export const createService = (domain: string): Axios => {
    const axiosInstance = new Axios({
        baseURL: `${process.env.NEXT_PUBLIC_API_URL}/${domain}`
    })

    return axiosInstance
}