export default function Loading() {
  return (
    <main className="mx-auto w-full max-w-6xl px-5 pt-14 sm:px-8 sm:pt-20">
      <div className="h-3 w-52 animate-pulse rounded-full bg-line" />
      <div className="mt-6 h-16 w-full max-w-3xl animate-pulse rounded-2xl bg-line/80" />
      <div className="mt-4 h-16 w-full max-w-2xl animate-pulse rounded-2xl bg-line/60" />
      <div className="mt-10 h-16 w-full animate-pulse rounded-2xl bg-line/60" />
      <div className="mt-10 grid gap-5 md:grid-cols-2">
        {[0, 1, 2, 3].map((item) => (
          <div
            key={item}
            className="h-64 animate-pulse rounded-2xl border border-line bg-card/60"
          />
        ))}
      </div>
    </main>
  );
}
