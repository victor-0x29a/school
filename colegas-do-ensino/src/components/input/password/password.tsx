"use client";

import { EyeClosedIcon, EyeOpenIcon } from "@radix-ui/react-icons";
import { unstable_PasswordToggleField as PasswordToggleField } from "radix-ui";
import "./password.css";
import { InputProps } from "../input.types";
import { Input } from "../common/input";

export const PasswordInput = (props: InputProps) => {
  return (
    <PasswordToggleField.Root>
      <div className="password__root">
        <Input {...props} className="password__input" />
        <PasswordToggleField.Toggle className="password__toggle">
          <PasswordToggleField.Icon
            visible={<EyeOpenIcon />}
            hidden={<EyeClosedIcon />}
          />
        </PasswordToggleField.Toggle>
      </div>
    </PasswordToggleField.Root>
  );
};
