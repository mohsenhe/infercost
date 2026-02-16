import { UserButton } from "@clerk/nextjs";

export default function DashboardLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <div className="min-h-screen bg-background">
      <header className="sticky top-0 z-50 border-b bg-background/95 backdrop-blur supports-[backdrop-filter]:bg-background/60">
        <div className="container flex h-14 items-center justify-between px-6">
          <div className="flex items-center gap-2">
            <span className="text-xl font-bold tracking-tight">
              KubeCostAI
            </span>
            <span className="hidden text-sm text-muted-foreground sm:inline">
              GPU Cost Attribution
            </span>
          </div>
          <UserButton afterSignOutUrl="/" />
        </div>
      </header>
      <main className="container px-6 py-6">{children}</main>
    </div>
  );
}
