const TILE_COUNT = 24;

export function Watermark({ name, identifier }: { name: string; identifier: string }) {
  const label = `${name} · ${identifier}`;
  return (
    <div aria-hidden="true" className="pointer-events-none fixed inset-0 z-10 overflow-hidden select-none">
      <div className="grid -rotate-[24deg] scale-150 grid-cols-3 gap-x-16 gap-y-24 opacity-[0.07]">
        {Array.from({ length: TILE_COUNT }, (_, index) => (
          <span key={index} className="text-lg font-extrabold whitespace-nowrap text-ink">
            {label}
          </span>
        ))}
      </div>
    </div>
  );
}
