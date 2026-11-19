import { UAParser } from 'ua-parser-js';
import fs from 'node:fs';

export interface ServerDeviceInfo {
  tipoDispositivo: 'Celular' | 'Tablet' | 'Notebook' | 'Computador';
  dispositivoFormatado: string;
  sistemaOperacional: string;
  distro: string;
  versaoSO: string;
  marca: string;
  modelo: string;
  navegador: string;
}

let cachedHostDistro: string | null = null;
let cachedHostPrettyName: string | null = null;

function getHostLinuxDistro(): { id: string; prettyName: string } {
  if (cachedHostDistro && cachedHostPrettyName) {
    return { id: cachedHostDistro, prettyName: cachedHostPrettyName };
  }

  try {
    if (fs.existsSync('/etc/os-release')) {
      const content = fs.readFileSync('/etc/os-release', 'utf-8');
      const idMatch = content.match(/^ID=["']?([^"'\n]+)/m);
      const prettyMatch = content.match(/^PRETTY_NAME=["']?([^"'\n]+)/m);
      
      const id = idMatch ? idMatch[1] : 'linux';
      const prettyName = prettyMatch ? prettyMatch[1] : 'Linux';

      if (/biglinux/i.test(content)) {
        cachedHostDistro = 'BigLinux';
        cachedHostPrettyName = 'BigLinux (Manjaro based)';
      } else {
        cachedHostDistro = id;
        cachedHostPrettyName = prettyName;
      }
      return { id: cachedHostDistro, prettyName: cachedHostPrettyName };
    }
  } catch {
    // Silencioso em caso de restrição
  }

  return { id: 'linux', prettyName: 'Linux' };
}

export function parseUserAgentHeaders(userAgentHeader?: string): ServerDeviceInfo {
  const ua = userAgentHeader || '';
  const parser = new UAParser(ua);
  const result = parser.getResult();

  let osName = result.os.name || 'Linux';
  let osVersion = result.os.version || '1.0';
  let distro = 'Linux';

  const isLinux = osName.toLowerCase().includes('linux') || /x11|linux/i.test(ua);

  if (isLinux) {
    if (/biglinux/i.test(ua)) {
      distro = 'BigLinux';
      osName = 'BigLinux';
    } else if (/ubuntu/i.test(ua)) {
      distro = 'Ubuntu';
      osName = 'Ubuntu';
    } else if (/debian/i.test(ua)) {
      distro = 'Debian';
      osName = 'Debian';
    } else if (/manjaro/i.test(ua)) {
      distro = 'Manjaro';
      osName = 'Manjaro';
    } else if (/arch/i.test(ua)) {
      distro = 'Arch Linux';
      osName = 'Arch Linux';
    } else if (/fedora/i.test(ua)) {
      distro = 'Fedora';
      osName = 'Fedora';
    } else if (/mint/i.test(ua)) {
      distro = 'Linux Mint';
      osName = 'Linux Mint';
    } else {
      const hostDistro = getHostLinuxDistro();
      distro = hostDistro.id === 'biglinux' ? 'BigLinux' : hostDistro.prettyName;
      osName = distro;
    }
  }

  // Foco exclusivo em dispositivos corporativos/comerciais de CRM: Celular, Tablet, Notebook ou Computador
  let tipo: ServerDeviceInfo['tipoDispositivo'] = 'Computador';
  const deviceType = result.device.type;

  if (deviceType === 'mobile' || /mobi|iphone/i.test(ua)) {
    tipo = 'Celular';
  } else if (deviceType === 'tablet' || /ipad|tablet/i.test(ua)) {
    tipo = 'Tablet';
  } else {
    // Computador / Notebook
    tipo = /laptop|macbook/i.test(ua) ? 'Notebook' : 'Computador';
  }

  let marca = result.device.vendor || '';
  let modelo = result.device.model || '';

  if (!marca && /iphone/i.test(ua)) { marca = 'Apple'; modelo = 'iPhone'; }
  if (!marca && /ipad/i.test(ua)) { marca = 'Apple'; modelo = 'iPad'; }

  let dispositivoFormatado = tipo;
  if (marca && modelo) dispositivoFormatado = `${tipo} (${marca} ${modelo})`;
  else if (distro) dispositivoFormatado = `${tipo} (${distro})`;

  return {
    tipoDispositivo: tipo,
    dispositivoFormatado,
    sistemaOperacional: osName,
    distro,
    versaoSO: osVersion,
    marca: marca || 'Genérico',
    modelo: modelo || 'Comercial',
    navegador: result.browser.name || 'Navegador Web',
  };
}
