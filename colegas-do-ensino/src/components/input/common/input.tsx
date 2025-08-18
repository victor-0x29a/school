"use client";

import { InputProps } from "../input.types";
import "./input.css";

const inputStyles =
  "w-full bg-transparent placeholder:text-slate-600 text-[var(--foreground)] text-sm border border-slate-600 rounded-md px-3 py-2 transition duration-300 ease focus:outline-none focus:border-slate-800 hover:border-slate-950 shadow-sm focus:shadow";

export const Input = (props: InputProps) => {
  const className = (props.className || "") + ` ${inputStyles}`;
  return <input {...props} className={className} />;
};
