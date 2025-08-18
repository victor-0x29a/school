"use client";

import { Container } from "@/components/container/Container";
import { ArrowRightIcon } from "@radix-ui/react-icons";
import { LoginForm as StudentLoginForm } from "../student/forms/login";
import { RegisterForm as UserRegisterForm } from "../user/forms/register";

import AcademicIcon from "../../../public/academic.svg";
import "./home.css";

import Image from "next/image";
import Link from "next/link";

import { useCallback, useState } from "react";
import { useParams } from "@/hooks/useParams";

export default function Home() {
  const { setParams, params } = useParams();

  const [formState, setFormState] = useState({
    register: params?.register === "open" && params?.login === "close",
    login: params?.login === "open",
    home: !(params?.login === "open" || params?.register === "open"),
  });

  const openLogin = useCallback(() => {
    setFormState({
      register: false,
      home: false,
      login: true,
    });
    setParams([
      ["login", "open"],
      ["register", "close"],
    ]);
  }, [setParams]);

  const openRegister = useCallback(() => {
    setFormState({
      register: true,
      home: false,
      login: false,
    });
    setParams([
      ["login", "close"],
      ["register", "open"],
    ]);
  }, [setParams]);

  return (
    <Container>
      <div
        className={
          "default__transition circle-container " +
          (formState.login ? "to-right" : "")
        }
      >
        <div className="default__transition circle-content flex items-center justify-center max-md:flex-col">
          {formState.home && (
            <>
              <Image
                src={AcademicIcon}
                alt="Icone acadêmico"
                width={400}
                className="w-[400px] max-md:w-[250px]"
              />

              <div className="column">
                <span
                  className="inline-block cursor-pointer hover:underline"
                  onClick={openLogin}
                >
                  <h1 className="font-bold text-2xl sm:font-medium">
                    Comece a estudar
                    <ArrowRightIcon
                      width={20}
                      height={20}
                      className="scale-150 sm:scale-120 inline-block ml-4"
                    />
                  </h1>
                </span>

                <Link
                  href={"teacher/login"}
                  className="block font-medium text-1xl hover:underline w-fit"
                >
                  Sou professor
                </Link>
              </div>
            </>
          )}
          {formState.login && (
            <div>
              <h1 className="font-bold text-2xl mb-4">Entrar como estudante</h1>
              <StudentLoginForm openRegister={openRegister} />
            </div>
          )}
          {formState.register && (
            <div>
              <h1 className="font-bold text-2xl mb-4">Cadastro de estudante</h1>
              <UserRegisterForm openLogin={openLogin} />
            </div>
          )}
        </div>
      </div>
    </Container>
  );
}
