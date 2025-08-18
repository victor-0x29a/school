"use client";

import { Button } from "@/components/button/button";
import { Input, PasswordInput } from "@/components/input";
import { Form } from "radix-ui";

export const LoginForm = ({ openRegister }: { openRegister: () => void }) => {
  return (
    <Form.Root>
      <Form.Field name="email">
        <div className="block">
          <Form.Label>E-mail</Form.Label>
        </div>
        <Form.Control asChild>
          <Input type="email" required placeholder="Digite seu email" />
        </Form.Control>
      </Form.Field>
      <Form.Field className="mt-2 mb-2" name="password">
        <div className="block">
          <Form.Label>Senha</Form.Label>
        </div>
        <Form.Control asChild>
          <PasswordInput placeholder="Digite sua senha" />
        </Form.Control>
      </Form.Field>
      <Form.Submit asChild>
        <Button className="w-full">Entrar</Button>
      </Form.Submit>
      <p
        onClick={openRegister}
        className="mt-1 block text-sm hover:underline w-fit cursor-pointer"
      >
        Não tenho uma conta
      </p>
    </Form.Root>
  );
};
