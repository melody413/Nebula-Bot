import * as yup from "yup";

const validationSchema = yup.object({
  licenseKey: yup.string().max(19).required(),
});

const initialValues = {
  licenseKey: "",
};

export const Login = {
  validationSchema,
  initialValues,
};
