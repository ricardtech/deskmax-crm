import { UAParser } from 'ua-parser-js';

export interface DeviceInfo {
  tipoDispositivo: 'Celular' | 'Tablet' | 'Notebook' | 'Computador';
  dispositivoFormatado: string;
  sistemaOperacional: string;
  distro: string | null;
  versaoSO: string;
  marca: string;
  modelo: string;
  navegador: string;
  versaoNavegador: string;
  resolucaoTela: string;
  orientacao: 'Paisagem' | 'Retrato';
}

const LINUX_DISTROS: { regex: RegExp; name: string }[] = [
  { regex: /biglinux/i, name: 'BigLinux' },
  { regex: /manjaro/i, name: 'Manjaro' },
  { regex: /arch\s*linux|archlinux/i, name: 'Arch Linux' },
  { regex: /endeavouros/i, name: 'EndeavourOS' },
  { regex: /garuda/i, name: 'Garuda Linux' },
  { regex: /artix/i, name: 'Artix Linux' },
  { regex: /ubuntu/i, name: 'Ubuntu' },
  { regex: /kubuntu/i, name: 'Kubuntu' },
  { regex: /xubuntu/i, name: 'Xubuntu' },
  { regex: /lubuntu/i, name: 'Lubuntu' },
  { regex: /debian/i, name: 'Debian' },
  { regex: /fedora/i, name: 'Fedora' },
  { regex: /nobara/i, name: 'Nobara' },
  { regex: /bazzite/i, name: 'Bazzite' },
  { regex: /linux\s*mint|linuxmint/i, name: 'Linux Mint' },
  { regex: /pop!_os|pop-os/i, name: 'Pop!_OS' },
  { regex: /zorin/i, name: 'Zorin OS' },
  { regex: /kali/i, name: 'Kali Linux' },
  { regex: /parrot/i, name: 'Parrot OS' },
  { regex: /mx\s*linux|mxlinux/i, name: 'MX Linux' },
  { regex: /deepin/i, name: 'Deepin' },
  { regex: /elementary/i, name: 'elementary OS' },
  { regex: /opensuse/i, name: 'openSUSE' },
  { regex: /centos/i, name: 'CentOS' },
  { regex: /red\s*hat|rhel/i, name: 'Red Hat' },
  { regex: /rocky/i, name: 'Rocky Linux' },
  { regex: /almalinux/i, name: 'AlmaLinux' },
  { regex: /gentoo/i, name: 'Gentoo' },
  { regex: /alpine/i, name: 'Alpine Linux' },
  { regex: /void\s*linux/i, name: 'Void Linux' },
  { regex: /slackware/i, name: 'Slackware' },
  { regex: /nixos/i, name: 'NixOS' },
  { regex: /cros\s+/i, name: 'ChromeOS' },
];

/**
 * Detecta detalhadamente as características do dispositivo comercial corporativo:
 * Celulares, Tablets, Computadores (Desktop) e Notebooks, com identificação
 * precisa da distribuição Linux e Sistema Operacional.
 */
export function detectClientDevice(): DeviceInfo {
  if (typeof window === 'undefined' || typeof navigator === 'undefined') {
    return {
      tipoDispositivo: 'Computador',
      dispositivoFormatado: 'Computador (Servidor / Local)',
      sistemaOperacional: 'Linux',
      distro: 'BigLinux',
      versaoSO: 'Rolling',
      marca: 'Linux',
      modelo: 'Workstation',
      navegador: 'Bun',
      versaoNavegador: '1.4',
      resolucaoTela: '1920x1080',
      orientacao: 'Paisagem',
    };
  }

  const ua = navigator.userAgent || '';
  const parser = new UAParser(ua);
  const result = parser.getResult();

  // 1. Detecção de SO e Distro
  let osName = result.os.name || 'Desconhecido';
  let osVersion = result.os.version || '';
  let distro: string | null = null;

  const isLinux = osName.toLowerCase().includes('linux') || /x11|linux/i.test(ua);

  if (isLinux) {
    for (const d of LINUX_DISTROS) {
      if (d.regex.test(ua)) {
        distro = d.name;
        break;
      }
    }

    if (!distro) {
      if (/biglinux/i.test(ua) || (window as unknown as { __BIGLINUX__?: boolean }).__BIGLINUX__) {
        distro = 'BigLinux';
      } else {
        distro = 'Linux';
      }
    }
    osName = distro;
  } else if (/windows/i.test(osName)) {
    if (osVersion === '10' && /Edg\/|Chrome\//.test(ua)) {
      osName = 'Windows 11 / 10';
    } else {
      osName = `Windows ${osVersion || '10'}`;
    }
  } else if (/mac/i.test(osName) || /macintosh/i.test(ua)) {
    osName = 'macOS';
  } else if (/ios/i.test(osName) || /iphone|ipod/i.test(ua)) {
    osName = 'iOS';
  } else if (/ipad/i.test(ua) || (navigator.platform === 'MacIntel' && navigator.maxTouchPoints > 1)) {
    osName = 'iPadOS';
  } else if (/android/i.test(osName) || /android/i.test(ua)) {
    osName = 'Android';
  }

  // 2. Detecção Exclusiva de Dispositivos Comerciais: Celular, Tablet, Notebook ou Computador
  const deviceType = result.device.type; // 'mobile', 'tablet'
  let tipo: DeviceInfo['tipoDispositivo'] = 'Computador';
  let marca = result.device.vendor || '';
  let modelo = result.device.model || '';

  const isTouch = navigator.maxTouchPoints > 0;
  const screenWidth = window.screen?.width || window.innerWidth || 1920;
  const screenHeight = window.screen?.height || window.innerHeight || 1080;
  const minDim = Math.min(screenWidth, screenHeight);
  const maxDim = Math.max(screenWidth, screenHeight);

  if (deviceType === 'mobile' || /mobi|iphone|android.*mobile/i.test(ua)) {
    tipo = 'Celular';
    if (!marca) {
      if (/iphone/i.test(ua)) marca = 'Apple';
      else if (/samsung|sm-[a-z0-9]+/i.test(ua)) marca = 'Samsung';
      else if (/xiaomi|redmi|poco/i.test(ua)) marca = 'Xiaomi';
      else if (/motorola|moto/i.test(ua)) marca = 'Motorola';
      else if (/pixel/i.test(ua)) marca = 'Google';
    }
  } else if (deviceType === 'tablet' || /ipad|tablet|playbook|silk/i.test(ua) || (osName === 'iPadOS')) {
    tipo = 'Tablet';
    if (!marca) {
      if (/ipad/i.test(ua) || osName === 'iPadOS') {
        marca = 'Apple';
        modelo = modelo || 'iPad';
      } else if (/samsung|sm-t/i.test(ua)) {
        marca = 'Samsung';
      }
    }
  } else {
    // Computador (Desktop) vs Notebook
    const hasBattery = 'getBattery' in navigator;
    const isLaptopResolution = maxDim <= 1920 && minDim <= 1080;

    if (hasBattery || (isTouch && isLaptopResolution)) {
      tipo = 'Notebook';
    } else {
      tipo = 'Computador';
    }

    if (/mac/i.test(osName)) {
      marca = 'Apple';
      modelo = tipo === 'Notebook' ? 'MacBook' : 'iMac / Mac Desktop';
    }
  }

  if (/iphone/i.test(ua) && !modelo) {
    modelo = 'iPhone';
    marca = 'Apple';
  }

  // 3. Resolução e Orientação
  const orientacao: DeviceInfo['orientacao'] = screenWidth >= screenHeight ? 'Paisagem' : 'Retrato';
  const resolucaoTela = `${screenWidth}x${screenHeight}`;

  // 4. Navegador
  const navegador = result.browser.name || 'Navegador Web';
  const versaoNavegador = result.browser.version || '';

  // Formatação comercial limpa
  let dispositivoFormatado: string = tipo;
  if (marca && modelo) {
    dispositivoFormatado = `${tipo} (${marca} ${modelo})`;
  } else if (marca) {
    dispositivoFormatado = `${tipo} (${marca})`;
  } else if (distro) {
    dispositivoFormatado = `${tipo} (${distro})`;
  } else if (osName) {
    dispositivoFormatado = `${tipo} (${osName})`;
  }

  return {
    tipoDispositivo: tipo,
    dispositivoFormatado,
    sistemaOperacional: osName,
    distro,
    versaoSO: osVersion || '1.0',
    marca: marca || 'Genérico',
    modelo: modelo || 'Comercial',
    navegador,
    versaoNavegador,
    resolucaoTela,
    orientacao,
  };
}
