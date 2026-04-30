"use client";

import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { useRouter } from "next/navigation";
import Link from "next/link";
import toast from "react-hot-toast";
import { useRegister } from "@/lib/hooks";
import { motion } from "framer-motion";

const schema = z.object({
  name:            z.string().min(2, "Name is required"),
  email:           z.string().email("Invalid email"),
  password:        z.string().min(6, "Minimum 6 characters"),
  confirmPassword: z.string(),
}).refine((d) => d.password === d.confirmPassword, {
  message: "Passwords do not match",
  path:    ["confirmPassword"],
});
type FormData = z.infer<typeof schema>;

export default function SignupPage() {
  const router   = useRouter();
  const register_ = useRegister();
  const { register, handleSubmit, formState: { errors } } = useForm<FormData>({
    resolver: zodResolver(schema),
  });

  const onSubmit = async ({ email, name, password }: FormData) => {
    register_.mutate({ email, name, password }, {
      onSuccess: () => { toast.success("Account created!"); router.push("/onboarding"); },
      onError:   (e: any) => toast.error(e?.response?.data?.detail ?? "Registration failed"),
    });
  };

  return (
    <div className="min-h-screen bg-gray-950 flex items-center justify-center px-4">
      <motion.div
        initial={{ opacity: 0, y: 20 }}
        animate={{ opacity: 1, y: 0 }}
        className="w-full max-w-md"
      >
        <div className="text-center mb-8">
          <h1 className="text-3xl font-black text-gray-100">
            Aptly <span className="text-brand-400">Go</span>
          </h1>
          <p className="text-gray-500 mt-2 text-sm">Start your learning journey</p>
        </div>

        <div className="card space-y-5">
          <h2 className="text-xl font-bold text-gray-100">Create account</h2>

          <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
            {[
              { name: "name",            label: "Full name",       type: "text",     ph: "Ada Lovelace" },
              { name: "email",           label: "Email",           type: "email",    ph: "you@example.com" },
              { name: "password",        label: "Password",        type: "password", ph: "••••••••" },
              { name: "confirmPassword", label: "Confirm password",type: "password", ph: "••••••••" },
            ].map(({ name, label, type, ph }) => (
              <div key={name}>
                <label className="block text-sm text-gray-400 mb-1.5">{label}</label>
                <input type={type} className="input" placeholder={ph}
                  {...register(name as keyof FormData)} />
                {errors[name as keyof FormData] && (
                  <p className="text-red-400 text-xs mt-1">
                    {errors[name as keyof FormData]?.message}
                  </p>
                )}
              </div>
            ))}
            <button
              type="submit"
              className="btn-primary w-full"
              disabled={register_.isPending}
            >
              {register_.isPending ? "Creating account…" : "Create account"}
            </button>
          </form>

          <p className="text-center text-sm text-gray-500">
            Already have an account?{" "}
            <Link href="/login" className="text-brand-400 hover:text-brand-300 font-medium">
              Sign in
            </Link>
          </p>
        </div>
      </motion.div>
    </div>
  );
}
