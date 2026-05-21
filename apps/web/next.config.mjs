/** @type {import('next').NextConfig} */
const nextConfig = {
  reactStrictMode: true,
  env: {
    HARNESS_URL: process.env.HARNESS_URL ?? "http://localhost:8080",
  },
};

export default nextConfig;
