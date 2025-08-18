"use client";

import { Button } from "@/components/button/button";
import { Input, PasswordInput } from "@/components/input";
import { Form } from "radix-ui";

export const RegisterForm = ({ openLogin }: { openLogin: () => void }) => {
  return (
    <Form.Root>
      <Form.Field name="name">
        <div className="block">
          <Form.Label>Primeiro nome</Form.Label>
        </div>
        <Form.Control asChild>
          <Input type="text" required placeholder="Insira seu primeiro nome" />
        </Form.Control>
      </Form.Field>
      <Form.Field name="email" className="mt-2">
        <div className="block">
          <Form.Label>E-mail</Form.Label>
        </div>
        <Form.Control asChild>
          <Input type="email" required placeholder="Insira seu email" />
        </Form.Control>
      </Form.Field>
      <Form.Field name="datebirth" className="mt-2">
        <div className="block">
          <Form.Label>Data de nascimento</Form.Label>
        </div>
        <Form.Control asChild>
          <Input type="date" required />
        </Form.Control>
      </Form.Field>
      <div className="flex flex-col gap-2 sm:flex-row mt-2 mb-2">
        <Form.Field name="password" className="w-full sm:w-auto">
          <div className="block">
            <Form.Label>Senha</Form.Label>
          </div>
          <Form.Control asChild>
            <PasswordInput placeholder="Insire uma senha" />
          </Form.Control>
        </Form.Field>
        <Form.Field name="password-confirmation" className="w-full sm:w-auto">
          <div className="block">
            <Form.Label>Sua senha novamente</Form.Label>
          </div>
          <Form.Control asChild>
            <PasswordInput placeholder="Repita sua senha" />
          </Form.Control>
        </Form.Field>
      </div>
      <Form.Submit asChild>
        <Button className="w-full">Cadastrar conta</Button>
      </Form.Submit>
      <p
        onClick={openLogin}
        className="mt-1 block text-sm hover:underline w-fit cursor-pointer"
      >
        Já tenho uma conta
      </p>
    </Form.Root>
  );
};
