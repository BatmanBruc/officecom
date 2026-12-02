import type { CapacitorConfig } from '@capacitor/cli'

const config: CapacitorConfig = {
  appId: 'ru.officecom.manager',
  appName: 'OfficeCom',
  webDir: 'dist',
  backgroundColor: '#f8fafc',
  server: {
    androidScheme: 'https',
    // Только для разработки: API сейчас работает по HTTP.
    // В production используйте HTTPS и уберите cleartext.
    cleartext: true,
  },
  android: {
    allowMixedContent: true,
  },
}

export default config
