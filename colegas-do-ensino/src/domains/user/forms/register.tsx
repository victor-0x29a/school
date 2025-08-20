"use client";

import { Button } from "@/components/button/button";
import { Input, PasswordInput } from "@/components/input";
import { Form } from "radix-ui";
import { Controller, UseFormRegister, useFormState } from "react-hook-form";

import dayjs from "dayjs";

import type { Control } from "react-hook-form";
import type { ChangeEvent } from "react";
import type { RegisterSchemaType } from "@/domains/home/schemas/User.schema";
import { ErrorLabel } from "@/components/form/errorLabel";

interface RegisterFormProps {
  openLogin: () => void;
  onSubmit: () => void;
  control: Control<RegisterSchemaType, unknown, RegisterSchemaType>;
  register: UseFormRegister<RegisterSchemaType>;
  isDisabled?: boolean;
}

export const RegisterForm = ({
  openLogin,
  onSubmit,
  control,
  register,
  isDisabled = false,
}: RegisterFormProps) => {
  const { errors } = useFormState({
    control,
  });
  return (
    <Form.Root>
      <Form.Field name="name">
        <div className="block">
          <Form.Label>Primeiro nome</Form.Label>
        </div>
        <ErrorLabel error={errors?.name} />
        <Form.Control asChild>
          <Input
            disabled={isDisabled}
            placeholder="Insira seu primeiro nome"
            {...register("name")}
          />
        </Form.Control>
      </Form.Field>
      <Form.Field name="email" className="mt-2">
        <div className="block">
          <Form.Label>E-mail</Form.Label>
        </div>
        <ErrorLabel error={errors?.email} />
        <Form.Control asChild>
          <Input
            disabled={isDisabled}
            placeholder="Insira seu email"
            {...register("email")}
          />
        </Form.Control>
      </Form.Field>
      <Form.Field name="dateBirth" className="mt-2">
        <div className="block">
          <Form.Label>Data de nascimento</Form.Label>
        </div>
        <ErrorLabel error={errors?.dateBirth} />
        <Form.Control asChild>
          <Controller
            control={control}
            name={"dateBirth"}
            render={({ field: { onChange, value } }) => (
              <Input
                disabled={isDisabled}
                type="date"
                required
                value={value}
                onChange={(currentValue: ChangeEvent<HTMLInputElement>) => {
                  onChange(
                    dayjs(currentValue.target.value).format("YYYY-MM-DD")
                  );
                }}
              />
            )}
          />
        </Form.Control>
      </Form.Field>
      <div className="flex flex-col gap-2 sm:flex-row mt-2 mb-2">
        <Form.Field
          name="password"
          className="w-full sm:w-auto flex flex-col justify-between items-start"
        >
          <div className="block">
            <Form.Label>Senha</Form.Label>
          </div>
          <ErrorLabel error={errors?.password} />
          <Form.Control asChild>
            <PasswordInput
              disabled={isDisabled}
              placeholder="Insire uma senha"
              {...register("password")}
            />
          </Form.Control>
        </Form.Field>
        <Form.Field name="passwordConfirmation" className="w-full sm:w-auto">
          <div className="block">
            <Form.Label>Sua senha novamente</Form.Label>
          </div>
          <ErrorLabel error={errors?.passwordConfirmation} />
          <Form.Control asChild>
            <PasswordInput
              disabled={isDisabled}
              placeholder="Repita sua senha"
              {...register("passwordConfirmation")}
            />
          </Form.Control>
        </Form.Field>
      </div>
      <Form.Submit asChild>
        <Button disabled={isDisabled} onClick={onSubmit} className="w-full">
          Cadastrar conta
        </Button>
      </Form.Submit>
      <p
        onClick={openLogin}
        className={
          "mt-1 block text-sm hover:underline w-fit cursor-pointer" +
          (isDisabled ? "pointer-events-none text-gray-500" : "")
        }
      >
        Já tenho uma conta
      </p>
    </Form.Root>
  );
};
