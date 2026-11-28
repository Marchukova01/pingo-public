import pingoLogo from './pingoLogo.png';

export default function Logo({ size = 32 }) {
  return (
    <img
      src={pingoLogo}
      width={size}s
      height={size}
      alt="Логотип"
    />
  );
}