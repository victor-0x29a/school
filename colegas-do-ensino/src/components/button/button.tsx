"use client";

import { ButtonProps } from "./button.types";

const styles =
  "py-2 px-2 inline-flex cursor-pointer justify-center items-center gap-x-2 text-sm font-medium rounded-lg border border-transparent bg-blue-600 text-white hover:bg-blue-700 focus:outline-hidden focus:bg-blue-700 disabled:opacity-50 disabled:pointer-events-none";

export const Button = (props: ButtonProps) => {
  const className = (props.className || "") + ` ${styles}`;
  return <button {...props} className={className} />;
};
