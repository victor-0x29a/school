import { RegisterUserDto } from "@/core/types/auth.types";
import dayjs from "dayjs";
import { object, string } from "yup";

export type RegisterSchemaType = Omit<RegisterUserDto, 'role'> & {
    passwordConfirmation: string
}

export const RegisterSchema = object().shape({
    name: string()
        .required('O primeiro nome é obrigatório')
        .typeError('Preencha o primeiro nome')
        .min(5, 'O primeiro nome deve ter no mínimo 5 caracteres')
        .max(25, 'O primeiro nome deve ter no máximo 25 caracteres'),
    email: string()
        .required('O email é obrigatório')
        .typeError('Preencha o email')
        .email('O email deve ser válido'),
    password: string()
        .required('A senha é obrigatória')
        .typeError('Preencha a senha')
        .min(8, 'O primeiro nome deve ter no mínimo 8 caracteres')
        .max(64, 'O primeiro nome deve ter no máximo 64 caracteres'),
    passwordConfirmation: string()
        .typeError('Preencha a confirmação de senha')
        .required('A confirmação de senha é obrigatória')
        .test({
            name: 'password-confirmation',
            message: 'As senhas não coincidem',
            test: (value, context) => {
                return value === context.parent.password
            }
        }),
    dateBirth: string()
        .typeError('Preencha a data de nascimento')
        .required('A data de nascimento é obrigatória')
        .test({
            name: 'date-birth-validation',
            message: 'Deve ter no mínimo 12 anos',
            test: (value) => {
                if (!value) return false;
                const date = dayjs(value);
                const now = dayjs();
                return now.diff(date, 'year') >= 12;
            }
        })
})