// Three.js scene for the landing page hero: an Android phone running the
// SigmaMsg app, connected by glowing links to the API, the messaging platform
// and a recipient. Loaded on demand by LandingHeroScene.client.vue.
import * as THREE from 'three'
import { RoundedBoxGeometry } from 'three/addons/geometries/RoundedBoxGeometry.js'
import { RoomEnvironment } from 'three/addons/environments/RoomEnvironment.js'

export type HeroNodeId = 'api' | 'platform' | 'recipient'

export interface HeroSceneOptions {
  canvas: HTMLCanvasElement
  container: HTMLElement
  labels: Partial<Record<HeroNodeId, HTMLElement | null>>
  reducedMotion: boolean
  compact: boolean
}

export interface HeroScene {
  setActive: (active: boolean) => void
  dispose: () => void
}

interface ChatMessage {
  dir: 'in' | 'out'
  text: string
  meta?: string
}

interface Packet {
  curve: THREE.Curve<THREE.Vector3>
  sprite: THREE.Sprite
  t: number
  speed: number
  reverse: boolean
}

const BLUE = 0x367cff
const CYAN = 0x00d4ff
const VIOLET = 0x895bff

const SCRIPT: ChatMessage[] = [
  { dir: 'out', text: 'Your verification code is 482913', meta: 'Delivered' },
  { dir: 'in', text: 'Got it, thank you!' },
  {
    dir: 'out',
    text: 'Order #2048 has shipped and arrives on Friday.',
    meta: 'Delivered',
  },
  { dir: 'in', text: 'Can we move my appointment to 4 PM?' },
  { dir: 'out', text: 'Done. See you at 4 PM today.', meta: 'Sent' },
  { dir: 'in', text: 'Perfect, thanks.' },
]

const FONT = "'Inter', system-ui, -apple-system, 'Segoe UI', sans-serif"
const MONO = "'JetBrains Mono', ui-monospace, monospace"

// ------------------------------------------------------------------ helpers

function roundRectPath(
  ctx: CanvasRenderingContext2D,
  x: number,
  y: number,
  w: number,
  h: number,
  r: number,
) {
  const radius = Math.min(r, w / 2, h / 2)
  ctx.beginPath()
  ctx.moveTo(x + radius, y)
  ctx.arcTo(x + w, y, x + w, y + h, radius)
  ctx.arcTo(x + w, y + h, x, y + h, radius)
  ctx.arcTo(x, y + h, x, y, radius)
  ctx.arcTo(x, y, x + w, y, radius)
  ctx.closePath()
}

function wrapText(
  ctx: CanvasRenderingContext2D,
  text: string,
  maxWidth: number,
): string[] {
  const words = text.split(' ')
  const lines: string[] = []
  let line = ''
  for (const word of words) {
    const test = line ? `${line} ${word}` : word
    if (ctx.measureText(test).width > maxWidth && line) {
      lines.push(line)
      line = word
    } else {
      line = test
    }
  }
  if (line) lines.push(line)
  return lines
}

function easeOutCubic(x: number) {
  return 1 - Math.pow(1 - x, 3)
}

function makeCanvas(width: number, height: number) {
  const canvas = document.createElement('canvas')
  canvas.width = width
  canvas.height = height
  const ctx = canvas.getContext('2d')
  if (!ctx) throw new Error('2D canvas is not available')
  return { canvas, ctx }
}

function roundedRectShape(w: number, h: number, r: number) {
  const shape = new THREE.Shape()
  const x = -w / 2
  const y = -h / 2
  shape.moveTo(x + r, y)
  shape.lineTo(x + w - r, y)
  shape.quadraticCurveTo(x + w, y, x + w, y + r)
  shape.lineTo(x + w, y + h - r)
  shape.quadraticCurveTo(x + w, y + h, x + w - r, y + h)
  shape.lineTo(x + r, y + h)
  shape.quadraticCurveTo(x, y + h, x, y + h - r)
  shape.lineTo(x, y + r)
  shape.quadraticCurveTo(x, y, x + r, y)
  return shape
}

// ShapeGeometry UVs follow the shape's own coordinates: map them to 0..1.
function roundedPlane(w: number, h: number, r: number) {
  const geometry = new THREE.ShapeGeometry(roundedRectShape(w, h, r), 12)
  const position = geometry.attributes.position as THREE.BufferAttribute
  const uv = geometry.attributes.uv as THREE.BufferAttribute
  for (let i = 0; i < position.count; i++) {
    uv.setXY(i, position.getX(i) / w + 0.5, position.getY(i) / h + 0.5)
  }
  uv.needsUpdate = true
  return geometry
}

// ------------------------------------------------------------------- scene

export function createHeroScene(options: HeroSceneOptions): HeroScene {
  const { canvas, container, labels, reducedMotion, compact } = options
  const disposables: { dispose: () => void }[] = []
  const track = <T extends { dispose: () => void }>(item: T): T => {
    disposables.push(item)
    return item
  }

  const renderer = new THREE.WebGLRenderer({
    canvas,
    antialias: true,
    alpha: true,
    powerPreference: 'high-performance',
  })
  renderer.setPixelRatio(Math.min(window.devicePixelRatio, compact ? 1.6 : 1.8))
  renderer.setClearColor(0x000000, 0)
  renderer.toneMapping = THREE.ACESFilmicToneMapping
  renderer.toneMappingExposure = 1.05
  renderer.outputColorSpace = THREE.SRGBColorSpace

  const scene = new THREE.Scene()
  const pmrem = track(new THREE.PMREMGenerator(renderer))
  const environment = new RoomEnvironment()
  const envMap = track(pmrem.fromScene(environment, 0.04).texture)
  environment.dispose()
  scene.environment = envMap
  scene.environmentIntensity = 0.45

  const camera = new THREE.PerspectiveCamera(30, 1, 0.1, 100)
  const world = new THREE.Group()
  scene.add(world)

  const anisotropy = renderer.capabilities.getMaxAnisotropy()

  // Shared radial glow used by sprites (packets, node halos, floor glow).
  const glow = makeCanvas(128, 128)
  const glowGradient = glow.ctx.createRadialGradient(64, 64, 0, 64, 64, 64)
  glowGradient.addColorStop(0, 'rgba(255,255,255,1)')
  glowGradient.addColorStop(0.18, 'rgba(255,255,255,0.85)')
  glowGradient.addColorStop(0.45, 'rgba(255,255,255,0.22)')
  glowGradient.addColorStop(1, 'rgba(255,255,255,0)')
  glow.ctx.fillStyle = glowGradient
  glow.ctx.fillRect(0, 0, 128, 128)
  const glowTexture = track(new THREE.CanvasTexture(glow.canvas))
  glowTexture.colorSpace = THREE.SRGBColorSpace

  const glowMaterial = (color: number, opacity = 1) =>
    track(
      new THREE.SpriteMaterial({
        map: glowTexture,
        color,
        transparent: true,
        opacity,
        depthWrite: false,
        blending: THREE.AdditiveBlending,
        toneMapped: false,
      }),
    )

  // ----------------------------------------------------------------- lights

  scene.add(new THREE.AmbientLight(0xa9c4ff, 0.35))
  const key = new THREE.DirectionalLight(0xe6efff, 2.4)
  key.position.set(-3.5, 5, 7)
  scene.add(key)
  const rim = new THREE.PointLight(CYAN, 70, 20, 2)
  rim.position.set(1.2, 1.8, -1.6)
  scene.add(rim)
  const fill = new THREE.PointLight(VIOLET, 55, 18, 2)
  fill.position.set(-4.6, -1.6, 2.4)
  scene.add(fill)

  // ------------------------------------------------------------------ phone

  const PHONE_W = 2.3
  const PHONE_H = 4.75
  const PHONE_D = 0.3
  const phone = new THREE.Group()
  phone.position.set(-1.55, 0.05, 0.6)
  phone.rotation.set(-0.05, 0.36, 0.02)
  world.add(phone)

  const body = new THREE.Mesh(
    track(new RoundedBoxGeometry(PHONE_W, PHONE_H, PHONE_D, 8, 0.34)),
    track(
      new THREE.MeshPhysicalMaterial({
        color: 0x0e1628,
        metalness: 0.85,
        roughness: 0.3,
        clearcoat: 1,
        clearcoatRoughness: 0.12,
      }),
    ),
  )
  phone.add(body)

  const buttonMaterial = track(
    new THREE.MeshStandardMaterial({
      color: 0x1b2740,
      metalness: 0.9,
      roughness: 0.35,
    }),
  )
  const buttonGeometry = track(new THREE.BoxGeometry(0.045, 0.52, 0.09))
  const powerButton = new THREE.Mesh(buttonGeometry, buttonMaterial)
  powerButton.position.set(PHONE_W / 2 + 0.012, 0.9, 0)
  const volumeButton = new THREE.Mesh(buttonGeometry, buttonMaterial)
  volumeButton.scale.y = 1.4
  volumeButton.position.set(PHONE_W / 2 + 0.012, 0.05, 0)
  phone.add(powerButton, volumeButton)

  // Screen: a canvas that draws a live chat in the SigmaMsg app.
  const SCREEN_W = PHONE_W - 0.15
  const SCREEN_H = PHONE_H - 0.15
  const screenPx = { w: 480, h: Math.round((480 * SCREEN_H) / SCREEN_W) }
  const screen = makeCanvas(screenPx.w, screenPx.h)
  const screenTexture = track(new THREE.CanvasTexture(screen.canvas))
  screenTexture.colorSpace = THREE.SRGBColorSpace
  screenTexture.anisotropy = anisotropy
  const screenMesh = new THREE.Mesh(
    track(roundedPlane(SCREEN_W, SCREEN_H, 0.27)),
    track(
      new THREE.MeshBasicMaterial({ map: screenTexture, toneMapped: false }),
    ),
  )
  screenMesh.position.z = PHONE_D / 2 + 0.003
  phone.add(screenMesh)

  // Glass reflection streak over the screen.
  const sheen = makeCanvas(256, 512)
  const sheenGradient = sheen.ctx.createLinearGradient(0, 0, 256, 512)
  sheenGradient.addColorStop(0, 'rgba(255,255,255,0)')
  sheenGradient.addColorStop(0.34, 'rgba(255,255,255,0)')
  sheenGradient.addColorStop(0.42, 'rgba(255,255,255,0.55)')
  sheenGradient.addColorStop(0.5, 'rgba(255,255,255,0)')
  sheenGradient.addColorStop(1, 'rgba(255,255,255,0)')
  sheen.ctx.fillStyle = sheenGradient
  sheen.ctx.fillRect(0, 0, 256, 512)
  const sheenTexture = track(new THREE.CanvasTexture(sheen.canvas))
  const sheenMesh = new THREE.Mesh(
    screenMesh.geometry,
    track(
      new THREE.MeshBasicMaterial({
        map: sheenTexture,
        transparent: true,
        opacity: 0.09,
        blending: THREE.AdditiveBlending,
        depthWrite: false,
        toneMapped: false,
      }),
    ),
  )
  sheenMesh.position.z = PHONE_D / 2 + 0.006
  phone.add(sheenMesh)

  // Soft contact shadow and cyan glow under the phone.
  const shadowCanvas = makeCanvas(256, 256)
  const shadowGradient = shadowCanvas.ctx.createRadialGradient(
    128,
    128,
    0,
    128,
    128,
    128,
  )
  shadowGradient.addColorStop(0, 'rgba(0,0,0,0.75)')
  shadowGradient.addColorStop(1, 'rgba(0,0,0,0)')
  shadowCanvas.ctx.fillStyle = shadowGradient
  shadowCanvas.ctx.fillRect(0, 0, 256, 256)
  const shadowTexture = track(new THREE.CanvasTexture(shadowCanvas.canvas))
  const floorY = -3.0
  const shadow = new THREE.Mesh(
    track(new THREE.PlaneGeometry(3.6, 1.5)),
    track(
      new THREE.MeshBasicMaterial({
        map: shadowTexture,
        transparent: true,
        depthWrite: false,
      }),
    ),
  )
  shadow.rotation.x = -Math.PI / 2
  shadow.position.set(phone.position.x, floorY + 0.01, phone.position.z)
  world.add(shadow)

  const floorGlow = new THREE.Sprite(glowMaterial(CYAN, 0.32))
  floorGlow.scale.set(6.5, 2.2, 1)
  floorGlow.position.set(phone.position.x + 0.4, floorY + 0.15, -0.4)
  world.add(floorGlow)

  // Perspective grid floor that fades out towards the edges.
  const grid = makeCanvas(1024, 512)
  grid.ctx.strokeStyle = 'rgba(80,150,255,0.55)'
  grid.ctx.lineWidth = 1.5
  for (let x = 0; x <= 1024; x += 48) {
    grid.ctx.beginPath()
    grid.ctx.moveTo(x, 0)
    grid.ctx.lineTo(x, 512)
    grid.ctx.stroke()
  }
  for (let y = 0; y <= 512; y += 48) {
    grid.ctx.beginPath()
    grid.ctx.moveTo(0, y)
    grid.ctx.lineTo(1024, y)
    grid.ctx.stroke()
  }
  grid.ctx.globalCompositeOperation = 'destination-in'
  const gridFade = grid.ctx.createRadialGradient(512, 256, 40, 512, 256, 480)
  gridFade.addColorStop(0, 'rgba(0,0,0,1)')
  gridFade.addColorStop(1, 'rgba(0,0,0,0)')
  grid.ctx.fillStyle = gridFade
  grid.ctx.fillRect(0, 0, 1024, 512)
  const gridTexture = track(new THREE.CanvasTexture(grid.canvas))
  gridTexture.colorSpace = THREE.SRGBColorSpace
  gridTexture.anisotropy = anisotropy
  const floor = new THREE.Mesh(
    track(new THREE.PlaneGeometry(20, 10)),
    track(
      new THREE.MeshBasicMaterial({
        map: gridTexture,
        transparent: true,
        opacity: 0.32,
        depthWrite: false,
        blending: THREE.AdditiveBlending,
        toneMapped: false,
      }),
    ),
  )
  floor.rotation.x = -Math.PI / 2
  floor.position.set(0.6, floorY, -1.5)
  world.add(floor)

  // ------------------------------------------------------- holographic panel

  let holoMesh: THREE.Mesh | null = null
  if (!compact) {
    const holo = makeCanvas(640, 400)
    const c = holo.ctx
    roundRectPath(c, 4, 4, 632, 392, 28)
    c.fillStyle = 'rgba(16,40,80,0.35)'
    c.fill()
    c.strokeStyle = 'rgba(0,212,255,0.55)'
    c.lineWidth = 3
    c.stroke()
    c.fillStyle = 'rgba(160,220,255,0.9)'
    c.font = `600 26px ${MONO}`
    c.fillText('DELIVERY ACTIVITY', 36, 62)
    c.strokeStyle = 'rgba(120,170,255,0.18)'
    c.lineWidth = 2
    for (let y = 110; y <= 350; y += 48) {
      c.beginPath()
      c.moveTo(36, y)
      c.lineTo(604, y)
      c.stroke()
    }
    const bars = [0.42, 0.58, 0.5, 0.74, 0.62, 0.86, 0.7, 0.92, 0.78]
    bars.forEach((value, index) => {
      const barH = value * 220
      const x = 48 + index * 62
      const barGradient = c.createLinearGradient(0, 350 - barH, 0, 350)
      barGradient.addColorStop(0, 'rgba(0,212,255,0.95)')
      barGradient.addColorStop(1, 'rgba(54,124,255,0.25)')
      c.fillStyle = barGradient
      roundRectPath(c, x, 350 - barH, 34, barH, 8)
      c.fill()
    })
    const holoTexture = track(new THREE.CanvasTexture(holo.canvas))
    holoTexture.colorSpace = THREE.SRGBColorSpace
    holoMesh = new THREE.Mesh(
      track(new THREE.PlaneGeometry(2.7, 1.69)),
      track(
        new THREE.MeshBasicMaterial({
          map: holoTexture,
          transparent: true,
          opacity: 0.55,
          depthWrite: false,
          blending: THREE.AdditiveBlending,
          side: THREE.DoubleSide,
          toneMapped: false,
        }),
      ),
    )
    holoMesh.position.set(-3.9, 1.15, -2.6)
    holoMesh.rotation.set(0.04, 0.55, 0)
    world.add(holoMesh)
  }

  // ---------------------------------------------------------------- nodes

  const nodeDefs: {
    id: HeroNodeId
    position: THREE.Vector3
    color: number
    scale: number
  }[] = [
    {
      id: 'api',
      position: new THREE.Vector3(1.15, 1.85, -0.5),
      color: CYAN,
      scale: 1,
    },
    {
      id: 'platform',
      position: new THREE.Vector3(3.05, 0.1, -1.2),
      color: BLUE,
      scale: 1.35,
    },
    {
      id: 'recipient',
      position: new THREE.Vector3(1.45, -1.95, 0.25),
      color: VIOLET,
      scale: 1,
    },
  ]

  const nodeGroups = new Map<HeroNodeId, THREE.Group>()
  const spinners: THREE.Object3D[] = []
  const coreGeometry = track(new THREE.SphereGeometry(0.13, 24, 24))
  const shellGeometry = track(new THREE.IcosahedronGeometry(0.42, 1))
  const ringGeometry = track(new THREE.TorusGeometry(0.62, 0.011, 8, 80))

  for (const def of nodeDefs) {
    const group = new THREE.Group()
    group.position.copy(def.position)
    group.scale.setScalar(def.scale)

    const core = new THREE.Mesh(
      coreGeometry,
      track(
        new THREE.MeshBasicMaterial({ color: def.color, toneMapped: false }),
      ),
    )
    const halo = new THREE.Sprite(glowMaterial(def.color, 0.95))
    halo.scale.setScalar(1.5)
    const shell = new THREE.Mesh(
      shellGeometry,
      track(
        new THREE.MeshBasicMaterial({
          color: def.color,
          wireframe: true,
          transparent: true,
          opacity: 0.35,
          toneMapped: false,
        }),
      ),
    )
    const ring = new THREE.Mesh(
      ringGeometry,
      track(
        new THREE.MeshBasicMaterial({
          color: def.color,
          transparent: true,
          opacity: 0.6,
          toneMapped: false,
        }),
      ),
    )
    ring.rotation.x = Math.PI / 2.3
    group.add(core, halo, shell, ring)
    spinners.push(shell, ring)

    if (def.id === 'platform') {
      const outerRing = new THREE.Mesh(
        ringGeometry,
        track(
          new THREE.MeshBasicMaterial({
            color: VIOLET,
            transparent: true,
            opacity: 0.45,
            toneMapped: false,
          }),
        ),
      )
      outerRing.scale.setScalar(1.35)
      outerRing.rotation.set(Math.PI / 2.8, 0.4, 0)
      group.add(outerRing)
      spinners.push(outerRing)
    }

    world.add(group)
    nodeGroups.set(def.id, group)
  }

  // ------------------------------------------------------- connection paths

  const phonePort = new THREE.Vector3(-0.55, 1.35, 0.85)
  const phonePortLow = new THREE.Vector3(-0.5, -1.2, 0.85)
  const api = nodeGroups.get('api')!.position
  const platform = nodeGroups.get('platform')!.position
  const recipient = nodeGroups.get('recipient')!.position

  const curves = [
    new THREE.QuadraticBezierCurve3(
      phonePort,
      new THREE.Vector3(0.2, 2.4, 0.4),
      api,
    ),
    new THREE.QuadraticBezierCurve3(
      api,
      new THREE.Vector3(2.6, 1.9, -0.9),
      platform,
    ),
    new THREE.QuadraticBezierCurve3(
      platform,
      new THREE.Vector3(2.9, -1.6, -0.3),
      recipient,
    ),
    new THREE.QuadraticBezierCurve3(
      phonePortLow,
      new THREE.Vector3(0.4, -2.1, 0.7),
      recipient,
    ),
  ]

  const lineMaterial = track(
    new THREE.MeshBasicMaterial({
      color: BLUE,
      transparent: true,
      opacity: 0.6,
      depthWrite: false,
      blending: THREE.AdditiveBlending,
      toneMapped: false,
    }),
  )
  const lineGlowMaterial = track(
    new THREE.MeshBasicMaterial({
      color: CYAN,
      transparent: true,
      opacity: 0.09,
      depthWrite: false,
      blending: THREE.AdditiveBlending,
      toneMapped: false,
    }),
  )
  for (const curve of curves) {
    world.add(
      new THREE.Mesh(
        track(new THREE.TubeGeometry(curve, 72, 0.013, 6)),
        lineMaterial,
      ),
    )
    world.add(
      new THREE.Mesh(
        track(new THREE.TubeGeometry(curve, 72, 0.05, 8)),
        lineGlowMaterial,
      ),
    )
  }

  // Packets travel along the paths: cyan for outgoing, violet for incoming.
  const packets: Packet[] = []
  const outgoingMaterial = glowMaterial(CYAN)
  const incomingMaterial = glowMaterial(VIOLET)
  curves.forEach((curve, index) => {
    const count = compact ? 1 : 2
    for (let i = 0; i < count; i++) {
      const reverse = index === 3 || (index === 1 && i === 1)
      const sprite = new THREE.Sprite(
        reverse ? incomingMaterial : outgoingMaterial,
      )
      sprite.scale.setScalar(0.42)
      world.add(sprite)
      packets.push({
        curve,
        sprite,
        t: (i / count + index * 0.21) % 1,
        speed: 0.22 + index * 0.025,
        reverse,
      })
    }
  })

  // -------------------------------------------------- floating message cards

  const cardDefs = [
    {
      text: 'POST /v1/messages/send',
      color: '#00d4ff',
      mono: true,
      x: -3.45,
      y: 2.85,
      z: -0.4,
    },
    {
      text: 'message.phone.received',
      color: '#a88bff',
      mono: true,
      x: 3.3,
      y: 2.3,
      z: -1.9,
    },
    {
      text: '✓✓  Delivered',
      color: '#2ee6a6',
      mono: false,
      x: -3.55,
      y: -1.55,
      z: 0.8,
    },
    {
      text: 'AES-256 · end-to-end',
      color: '#7fb0ff',
      mono: false,
      x: 3.65,
      y: -1.75,
      z: -0.7,
    },
  ].slice(0, compact ? 2 : 4)

  const cards: { mesh: THREE.Mesh; baseY: number; phase: number }[] = []
  const cardCanvases: (() => void)[] = []
  cardDefs.forEach((def, index) => {
    const card = makeCanvas(560, 128)
    const texture = track(new THREE.CanvasTexture(card.canvas))
    texture.colorSpace = THREE.SRGBColorSpace
    texture.anisotropy = anisotropy
    const draw = () => {
      const c = card.ctx
      c.clearRect(0, 0, 560, 128)
      roundRectPath(c, 4, 4, 552, 120, 34)
      c.fillStyle = 'rgba(12,22,40,0.86)'
      c.fill()
      c.lineWidth = 3
      c.strokeStyle = `${def.color}99`
      c.stroke()
      c.fillStyle = def.color
      c.beginPath()
      c.arc(54, 64, 11, 0, Math.PI * 2)
      c.fill()
      c.font = def.mono ? `500 34px ${MONO}` : `600 36px ${FONT}`
      c.fillStyle = '#eef4ff'
      c.textBaseline = 'middle'
      c.fillText(def.text, 86, 66, 440)
      texture.needsUpdate = true
    }
    draw()
    cardCanvases.push(draw)
    const mesh = new THREE.Mesh(
      track(new THREE.PlaneGeometry(2.1, 0.48)),
      track(
        new THREE.MeshBasicMaterial({
          map: texture,
          transparent: true,
          depthWrite: false,
          toneMapped: false,
        }),
      ),
    )
    mesh.position.set(def.x, def.y, def.z)
    world.add(mesh)
    cards.push({ mesh, baseY: def.y, phase: index * 1.7 })
  })

  // --------------------------------------------------------------- particles

  const particleCount = compact ? 260 : 700
  const positions = new Float32Array(particleCount * 3)
  const colors = new Float32Array(particleCount * 3)
  const palette = [
    new THREE.Color(BLUE),
    new THREE.Color(CYAN),
    new THREE.Color(VIOLET),
  ]
  const white = new THREE.Color(0xffffff)
  for (let i = 0; i < particleCount; i++) {
    positions[i * 3] = THREE.MathUtils.randFloatSpread(20)
    positions[i * 3 + 1] = THREE.MathUtils.randFloat(-4.5, 5)
    positions[i * 3 + 2] = THREE.MathUtils.randFloat(-10, 2.5)
    const color = palette[i % 3]!.clone().lerp(white, Math.random() * 0.4)
    colors[i * 3] = color.r
    colors[i * 3 + 1] = color.g
    colors[i * 3 + 2] = color.b
  }
  const particleGeometry = track(new THREE.BufferGeometry())
  particleGeometry.setAttribute(
    'position',
    new THREE.BufferAttribute(positions, 3),
  )
  particleGeometry.setAttribute('color', new THREE.BufferAttribute(colors, 3))
  const particles = new THREE.Points(
    particleGeometry,
    track(
      new THREE.PointsMaterial({
        size: 0.06,
        map: glowTexture,
        vertexColors: true,
        transparent: true,
        opacity: 0.85,
        depthWrite: false,
        blending: THREE.AdditiveBlending,
        sizeAttenuation: true,
        toneMapped: false,
      }),
    ),
  )
  scene.add(particles)

  // ------------------------------------------------------------ phone screen

  const history: ChatMessage[] = SCRIPT.slice(0, reducedMotion ? 4 : 3)
  let nextIndex = history.length
  let enterProgress = 1
  let screenTimer = 0

  function drawScreen() {
    const c = screen.ctx
    const { w, h } = screenPx

    const background = c.createLinearGradient(0, 0, 0, h)
    background.addColorStop(0, '#0e1c34')
    background.addColorStop(1, '#060b15')
    c.fillStyle = background
    c.fillRect(0, 0, w, h)
    const halo = c.createRadialGradient(
      w * 0.8,
      h * 0.15,
      0,
      w * 0.8,
      h * 0.15,
      w,
    )
    halo.addColorStop(0, 'rgba(0,212,255,0.16)')
    halo.addColorStop(1, 'rgba(0,212,255,0)')
    c.fillStyle = halo
    c.fillRect(0, 0, w, h)

    // Status bar and camera cut-out.
    c.fillStyle = '#e9f0ff'
    c.font = `600 24px ${FONT}`
    c.textBaseline = 'middle'
    c.fillText('9:41', 40, 44)
    roundRectPath(c, w / 2 - 58, 24, 116, 38, 19)
    c.fillStyle = '#000'
    c.fill()
    for (let i = 0; i < 4; i++) {
      c.fillStyle = 'rgba(233,240,255,0.9)'
      c.fillRect(w - 128 + i * 9, 50 - i * 5, 6, 8 + i * 5)
    }
    roundRectPath(c, w - 82, 34, 44, 22, 6)
    c.strokeStyle = 'rgba(233,240,255,0.8)'
    c.lineWidth = 2
    c.stroke()
    c.fillStyle = '#2ee6a6'
    c.fillRect(w - 78, 38, 30, 14)

    // App header.
    const avatar = c.createLinearGradient(30, 100, 86, 156)
    avatar.addColorStop(0, '#367cff')
    avatar.addColorStop(1, '#00d4ff')
    c.fillStyle = avatar
    c.beginPath()
    c.arc(60, 132, 28, 0, Math.PI * 2)
    c.fill()
    c.fillStyle = '#04101f'
    c.font = `700 22px ${FONT}`
    c.fillText('SMS', 39, 133)
    c.fillStyle = '#f5f8ff'
    c.font = `600 26px ${FONT}`
    c.fillText('SigmaMsg Gateway', 104, 120)
    c.fillStyle = '#2ee6a6'
    c.beginPath()
    c.arc(110, 152, 6, 0, Math.PI * 2)
    c.fill()
    c.fillStyle = '#9aaac0'
    c.font = `500 20px ${FONT}`
    c.fillText('Online · SIM 1 · heartbeat OK', 124, 153)
    c.fillStyle = 'rgba(154,170,192,0.16)'
    c.fillRect(24, 188, w - 48, 2)

    // Chat bubbles, laid out from the bottom up.
    const chatTop = 206
    const chatBottom = h - 150
    const maxBubble = w * 0.7
    c.font = `500 23px ${FONT}`
    const layouts = history.map((message) => {
      const lines = wrapText(c, message.text, maxBubble - 40)
      const width = Math.min(
        maxBubble,
        Math.max(...lines.map((line) => c.measureText(line).width)) + 40,
      )
      const height = lines.length * 31 + 26 + (message.meta ? 28 : 0)
      return { message, lines, width, height }
    })
    const gap = 16
    const lastHeight = layouts.at(-1)?.height ?? 0
    const eased = easeOutCubic(enterProgress)
    let y = chatBottom + (1 - eased) * (lastHeight + gap)
    c.save()
    c.beginPath()
    c.rect(0, chatTop, w, chatBottom - chatTop + 4)
    c.clip()
    for (let i = layouts.length - 1; i >= 0; i--) {
      const layout = layouts[i]!
      const bubbleH = layout.height - (layout.message.meta ? 28 : 0)
      y -= layout.height
      if (y + layout.height < chatTop) break
      const outgoing = layout.message.dir === 'out'
      const x = outgoing ? w - 26 - layout.width : 26
      c.globalAlpha = i === layouts.length - 1 ? eased : 1
      roundRectPath(c, x, y, layout.width, bubbleH, 22)
      if (outgoing) {
        const fillGradient = c.createLinearGradient(
          x,
          y,
          x + layout.width,
          y + bubbleH,
        )
        fillGradient.addColorStop(0, '#4d8cff')
        fillGradient.addColorStop(1, '#00c8f5')
        c.fillStyle = fillGradient
      } else {
        c.fillStyle = '#17263f'
      }
      c.fill()
      c.fillStyle = outgoing ? '#03101f' : '#e8eefc'
      c.font = `500 23px ${FONT}`
      layout.lines.forEach((line, lineIndex) => {
        c.fillText(line, x + 20, y + 28 + lineIndex * 31)
      })
      if (layout.message.meta) {
        c.font = `500 18px ${FONT}`
        c.fillStyle =
          layout.message.meta === 'Delivered' ? '#2ee6a6' : '#9aaac0'
        const meta = `✓✓ ${layout.message.meta}`
        c.fillText(
          meta,
          x + layout.width - c.measureText(meta).width - 6,
          y + bubbleH + 16,
        )
      }
      c.globalAlpha = 1
      y -= gap
    }
    c.restore()

    // Sending queue widget.
    roundRectPath(c, 24, h - 124, w - 48, 92, 26)
    c.fillStyle = 'rgba(16,28,48,0.95)'
    c.fill()
    c.strokeStyle = 'rgba(0,212,255,0.35)'
    c.lineWidth = 2
    c.stroke()
    c.fillStyle = '#f5f8ff'
    c.font = `600 21px ${FONT}`
    c.fillText('Sending queue', 48, h - 92)
    c.fillStyle = '#9aaac0'
    c.font = `500 18px ${MONO}`
    c.fillText('3 msg/min · 1 every 20s', 48, h - 62)
    const pulse = (screenTimer % 2.8) / 2.8
    roundRectPath(c, w - 150, h - 86, 104, 14, 7)
    c.fillStyle = 'rgba(154,170,192,0.18)'
    c.fill()
    roundRectPath(
      c,
      w - 150,
      h - 86,
      104 * (reducedMotion ? 0.6 : pulse),
      14,
      7,
    )
    c.fillStyle = '#00d4ff'
    c.fill()

    screenTexture.needsUpdate = true
  }

  // ------------------------------------------------------------ interaction

  const pointer = { x: 0, y: 0 }
  const onPointerMove = (event: PointerEvent) => {
    const rect = container.getBoundingClientRect()
    pointer.x = ((event.clientX - rect.left) / rect.width) * 2 - 1
    pointer.y = ((event.clientY - rect.top) / rect.height) * 2 - 1
  }
  const onPointerLeave = () => {
    pointer.x = 0
    pointer.y = 0
  }
  if (!reducedMotion) {
    container.addEventListener('pointermove', onPointerMove)
    container.addEventListener('pointerleave', onPointerLeave)
  }

  // ------------------------------------------------------------ layout/fit

  let cameraDistance = 14
  let width = 1
  let height = 1
  const lookAt = new THREE.Vector3(0, 0, 0)

  function fit() {
    width = Math.max(1, container.clientWidth)
    height = Math.max(1, container.clientHeight)
    renderer.setSize(width, height, false)
    camera.aspect = width / height
    const halfFov = THREE.MathUtils.degToRad(camera.fov / 2)
    const needHeight = compact ? 6.6 : 7.2
    const needWidth = compact ? 7 : 9.6
    const byHeight = needHeight / (2 * Math.tan(halfFov))
    const byWidth = needWidth / (2 * Math.tan(halfFov) * camera.aspect)
    cameraDistance = Math.max(byHeight, byWidth) + 0.6
    camera.updateProjectionMatrix()
  }

  const projected = new THREE.Vector3()
  function updateLabels() {
    for (const [id, group] of nodeGroups) {
      const label = labels[id]
      if (!label) continue
      group.getWorldPosition(projected)
      projected.project(camera)
      const x = (projected.x * 0.5 + 0.5) * width
      const y = (-projected.y * 0.5 + 0.5) * height
      label.style.setProperty('--x', `${x.toFixed(1)}px`)
      label.style.setProperty('--y', `${y.toFixed(1)}px`)
      label.style.opacity = projected.z < 1 ? '1' : '0'
    }
  }

  // ---------------------------------------------------------------- update

  let elapsed = 0
  let intro = reducedMotion ? 1 : 0

  function update(delta: number) {
    elapsed += delta
    intro = Math.min(1, intro + delta / 1.8)
    const introEase = easeOutCubic(intro)

    camera.position.set(0.2, 0.35, cameraDistance + (1 - introEase) * 3)
    camera.lookAt(lookAt)

    world.rotation.y += (pointer.x * 0.2 - world.rotation.y) * 0.045
    world.rotation.x += (pointer.y * 0.08 - world.rotation.x) * 0.045

    phone.position.y = 0.05 + Math.sin(elapsed * 0.9) * 0.08
    phone.rotation.y = 0.36 + Math.sin(elapsed * 0.45) * 0.05
    shadow.scale.setScalar(1 - Math.sin(elapsed * 0.9) * 0.04)

    for (const spinner of spinners) {
      spinner.rotation.z += delta * 0.6
      spinner.rotation.y += delta * 0.25
    }
    for (const card of cards) {
      card.mesh.position.y =
        card.baseY + Math.sin(elapsed * 0.7 + card.phase) * 0.09
      card.mesh.quaternion.copy(camera.quaternion)
    }
    if (holoMesh) {
      holoMesh.position.y = 1.15 + Math.sin(elapsed * 0.5) * 0.06
    }
    for (const packet of packets) {
      packet.t = (packet.t + delta * packet.speed) % 1
      const t = packet.reverse ? 1 - packet.t : packet.t
      packet.curve.getPoint(t, packet.sprite.position)
      const fade = Math.sin(packet.t * Math.PI)
      packet.sprite.scale.setScalar(0.18 + fade * 0.3)
    }
    particles.rotation.y = elapsed * 0.012
    particles.position.y = Math.sin(elapsed * 0.2) * 0.15

    // New chat message every few seconds.
    screenTimer += delta
    if (screenTimer >= 2.8) {
      screenTimer = 0
      history.push(SCRIPT[nextIndex % SCRIPT.length]!)
      nextIndex++
      if (history.length > 6) history.shift()
      enterProgress = 0
    }
    if (enterProgress < 1) {
      enterProgress = Math.min(1, enterProgress + delta / 0.55)
    }
    drawScreen()
  }

  function render() {
    renderer.render(scene, camera)
    updateLabels()
  }

  // ------------------------------------------------------------ lifecycle

  let running = false
  let wantActive = true
  let lastFrame = 0

  function frame(time: number) {
    const delta = lastFrame ? (time - lastFrame) / 1000 : 0
    lastFrame = time
    update(Math.min(Math.max(delta, 0), 0.05))
    render()
  }

  function start() {
    if (running || reducedMotion) return
    lastFrame = 0
    renderer.setAnimationLoop(frame)
    running = true
  }

  function stop() {
    if (!running) return
    renderer.setAnimationLoop(null)
    running = false
  }

  function renderStill() {
    camera.position.set(0.2, 0.35, cameraDistance)
    camera.lookAt(lookAt)
    drawScreen()
    for (const card of cards) card.mesh.quaternion.copy(camera.quaternion)
    for (const packet of packets) {
      packet.curve.getPoint(
        packet.reverse ? 1 - packet.t : packet.t,
        packet.sprite.position,
      )
      packet.sprite.scale.setScalar(0.34)
    }
    render()
  }

  const resizeObserver = new ResizeObserver(() => {
    fit()
    if (!running) renderStill()
  })
  resizeObserver.observe(container)

  const onVisibility = () => {
    if (document.hidden) stop()
    else if (wantActive) start()
  }
  document.addEventListener('visibilitychange', onVisibility)

  fit()
  drawScreen()
  renderStill()

  // Redraw canvases once the web fonts are ready so text uses Inter.
  document.fonts?.ready.then(() => {
    cardCanvases.forEach((draw) => draw())
    drawScreen()
    if (!running) renderStill()
  })

  return {
    setActive(active: boolean) {
      wantActive = active
      if (active && !document.hidden) start()
      else stop()
    },
    dispose() {
      stop()
      resizeObserver.disconnect()
      document.removeEventListener('visibilitychange', onVisibility)
      container.removeEventListener('pointermove', onPointerMove)
      container.removeEventListener('pointerleave', onPointerLeave)
      for (const item of disposables) item.dispose()
      renderer.dispose()
    },
  }
}
