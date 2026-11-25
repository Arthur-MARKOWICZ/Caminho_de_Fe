// Classes dos botões do quiz (DESIGN.md › Buttons): retângulo reto, sem
// sombra. Primário em sinal, um por tela, com "→" à direita quando avança;
// secundário com contorno de tinta que se inverte no hover. Ambos têm no
// mínimo 48px de altura e ocupam a largura toda no celular.

export const primaryButton =
  'type-ui inline-flex min-h-12 w-full items-center justify-between gap-6 bg-primary px-4 py-[14px] font-extrabold text-primary-foreground hover:bg-primary-hover disabled:cursor-not-allowed disabled:opacity-50 disabled:hover:bg-primary sm:w-auto'

export const secondaryButton =
  'type-ui inline-flex min-h-12 w-full items-center justify-center gap-6 border-[1.5px] border-foreground px-4 py-3 font-bold text-foreground hover:bg-foreground hover:text-background sm:w-auto'
