"use client";

import { RegisterForm } from "@/domains/user/forms/register";
import { yupResolver } from "@hookform/resolvers/yup";
import { useForm } from "react-hook-form";
import { RegisterSchema } from "../schemas/User.schema";
import type { RegisterSchemaType } from "../schemas/User.schema";
import { useCallback, useState } from "react";
import { registerUser } from "@/core";
import { useToast } from "@/hooks/useToast";

export const RegisterState = ({ openLogin }: { openLogin: () => void }) => {
  const [isLoading, setIsLoading] = useState(false);

  const { addToast } = useToast();

  const { register, control, handleSubmit } = useForm<RegisterSchemaType>({
    resolver: yupResolver(RegisterSchema),
  });

  const postRegister = useCallback(
    (data: RegisterSchemaType) => {
      if (isLoading) return;
      setIsLoading(true);
      return registerUser({
        dateBirth: data.dateBirth,
        email: data.email,
        name: data.name,
        password: data.password,
        role: "student",
      })
        .then(() => window.alert("Usuario cadastrado"))
        .finally(() => setIsLoading(false));
    },
    [isLoading]
  );

  const onSubmit = handleSubmit(postRegister, (error) => {
    console.warn(error);
    addToast("ei kkkk", "Erro");
  });

  return (
    <div>
      <h1 className="font-bold text-2xl mb-4">Cadastro de conta</h1>
      <RegisterForm
        control={control}
        register={register}
        openLogin={openLogin}
        onSubmit={onSubmit}
        isDisabled={isLoading}
      />
    </div>
  );
};
