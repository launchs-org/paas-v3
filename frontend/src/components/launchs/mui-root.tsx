// Material UI のテーマ。明暗は画面の切り替えに合わせ、色は globals.css の変数と同じ値にする。

import { createTheme, StyledEngineProvider, ThemeProvider as MuiThemeProvider } from '@mui/material/styles'
import { useMemo } from 'react'
import { useTheme } from '@/components/launchs/theme-provider'

export function MuiRoot({ children }: { children: React.ReactNode }) {
  const { theme } = useTheme()
  const muiTheme = useMemo(() => {
    const dark = theme === 'dark'
    return createTheme({
      palette: {
        mode: theme,
        primary: { main: dark ? '#8ab4f8' : '#1a73e8' },
        error: { main: dark ? '#f28b82' : '#d93025' },
        success: { main: dark ? '#81c995' : '#188038' },
        warning: { main: dark ? '#fdd663' : '#b06000' },
        text: { primary: dark ? '#e8eaed' : '#202124', secondary: dark ? '#9aa0a6' : '#5f6368' },
        divider: dark ? '#3c4043' : '#dadce0',
        background: { default: dark ? '#17181a' : '#f8f9fa', paper: dark ? '#202124' : '#ffffff' },
      },
      shape: { borderRadius: 8 },
      typography: { fontFamily: 'var(--font-sans)', button: { textTransform: 'none', fontWeight: 500, letterSpacing: '0.02em' } },
      components: {
        MuiButton: { defaultProps: { disableElevation: true }, styleOverrides: { root: { minWidth: 0, lineHeight: 1.5, borderRadius: 8 } } },
        MuiToggleButtonGroup: { styleOverrides: { root: { borderRadius: 8 } } },
        MuiPaper: { styleOverrides: { root: { backgroundImage: 'none' } } },
        MuiTooltip: { defaultProps: { arrow: true } },
      },
    })
  }, [theme])
  return (
    // Tailwind の指定で上書きできるように、MUI の見た目は utilities より下の層に置く。
    <StyledEngineProvider enableCssLayer>
      <MuiThemeProvider theme={muiTheme}>{children}</MuiThemeProvider>
    </StyledEngineProvider>
  )
}
