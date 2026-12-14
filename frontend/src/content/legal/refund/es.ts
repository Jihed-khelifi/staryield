// Refund & Cancellation Policy (Figma 1360:2766). English text is the Figma copy; fr/es are translations.
// Keep section and block ids identical across locales (npm run test:content).
// Acknowledgement (2 business days), refund submission (5 business days) and the card-statement descriptor
// (STARYIELD MEDIA LLC) were confirmed by the business on 2026-11-13 (docs/legal-review-checklist.md row 65).
// Growth release: §2 describes the configured sign-up offer (admin setting, no fixed number of minutes: checklist row 74),
// free mode and the free tools; §6 adds free minutes and referral reward minutes; §12 adds their forfeiture on closure.
import type { LegalDocumentContent } from "@/content/legal/types";

const content: LegalDocumentContent = {
  "meta": {
    "version": "2026-12-14",
    "effective": "2026-12-14",
    "lastUpdated": "2026-12-14",
    "badge": "STARYIELD · POLÍTICAS",
    "title": "Política de reembolso y cancelación"
  },
  "labels": {
    "toc": "En esta página",
    "effective": "Fecha de entrada en vigor:",
    "lastUpdated": "Última actualización:",
    "backToTop": "Volver arriba"
  },
  "intro": [
    {
      "type": "p",
      "text": "Esta política explica los reembolsos de los paquetes de créditos, las lecturas psíquicas y los créditos promocionales adquiridos a través de Staryield, operado por Staryield Media LLC. También explica cómo se tratan los minutos gratuitos, incluidas las recompensas por referidos, y nuestras funciones gratuitas."
    },
    {
      "type": "p",
      "text": "Al comprar créditos o utilizar servicios de pago, usted reconoce esta política. Nada de lo aquí dispuesto limita los derechos que le otorgue la legislación aplicable en materia de protección de los consumidores."
    }
  ],
  "sections": [
    {
      "id": "one-time-purchases",
      "n": "1",
      "title": "Compras únicas",
      "blocks": [
        {
          "type": "p",
          "text": "Los paquetes de créditos son compras únicas. No ofrecemos suscripciones ni recargas automáticas: un paquete nunca crea una membresía recurrente y no recargamos su método de pago cuando su saldo es bajo."
        }
      ]
    },
    {
      "id": "free-trial",
      "n": "2",
      "title": "Prueba gratuita",
      "blocks": [
        {
          "type": "p",
          "text": "Cuando nuestra oferta de registro está disponible, las cuentas nuevas reciben una cantidad de minutos de lectura gratuitos sin necesidad de facilitar un método de pago. Staryield fija la cantidad de minutos y la muestra en nuestra página de [Precios](/pricing) y durante el registro. Podemos cambiar la oferta o desactivarla en cualquier momento; un cambio solo se aplica a las cuentas creadas después, de modo que usted recibe la oferta vigente en el momento en que se crea su cuenta. La oferta es solo para cuentas nuevas, una por persona. La prueba no requiere ninguna compra, no se convierte en una suscripción y no genera ningún cargo. Los minutos de prueba gratuitos no tienen valor en efectivo ni valor reembolsable."
        },
        {
          "type": "p",
          "text": "En los nuevos chats, la espera de pago pausa la facturación y el envío para ambos participantes. Los mensajes anteriores siguen visibles. Si recarga a tiempo, la consulta se reanuda a la tarifa indicada y se cobra el minuto siguiente. En caso contrario, la consulta termina. Las reglas siguientes sobre respuestas ocultas solo se aplican a chats anteriores compatibles. Si sus minutos gratuitos se agotan durante una consulta en vivo, la consulta se pone en espera durante un breve tiempo en lugar de terminar (véanse los [Términos de uso](/terms#free-trials-and-promotional-offers)). La espera no se cobra: solo paga si añade Créditos para continuar o si más tarde decide revelar las respuestas ocultas durante la espera, y se le muestra antes el precio."
        },
        {
          "type": "p",
          "text": "Las ofertas que se muestran en los botones de reserva, las páginas o los recordatorios, como «minutos gratis para nuevos miembros», describen la oferta vigente en el momento en que se mostraron y siguen las mismas reglas. Abrir la pantalla de recarga o elegir un paquete no completa la compra. Revise el importe total antes de confirmar el pago."
        },
        {
          "type": "h4",
          "id": "refund-free-mode",
          "title": "Chats gratis para todos («modo gratuito»):"
        },
        {
          "type": "p",
          "text": "De vez en cuando podemos hacer gratis los chats en vivo para todos durante un periodo limitado, y los botones de reserva pueden mostrar entonces «Gratis por tiempo limitado». Un chat solicitado mientras el modo gratuito está activo no consume minutos gratuitos ni Créditos y no implica ningún pago, por lo que no hay nada que reembolsar. Los Créditos que compre durante el modo gratuito quedan cubiertos por esta política como de costumbre. Consulte los [Términos de uso, Sección 6.1.4](/terms#free-trials-and-promotional-offers)."
        },
        {
          "type": "h4",
          "id": "refund-free-tools",
          "title": "Calculadoras, imágenes de resultados y páginas de guía gratuitas:"
        },
        {
          "type": "p",
          "text": "Nuestras calculadoras (incluidas la carta natal completa, la calculadora de la carta de nacimiento del tarot y la calculadora de compatibilidad de signos), las imágenes de resultados que puede crear y compartir a partir de ellas, el informe de la calculadora enviado por correo electrónico y nuestras páginas de guía sobre los números del camino de vida, las cartas de nacimiento del tarot y las parejas de signos del zodiaco son gratuitos ([Términos de uso, Sección 2.5](/terms#free-calculators-and-guides)). Usarlos no implica ningún pago ni consume Créditos ni minutos gratuitos, por lo que no hay nada que reembolsar por ellos."
        }
      ]
    },
    {
      "id": "credit-delivery",
      "n": "3",
      "title": "Entrega de los créditos",
      "blocks": [
        {
          "type": "p",
          "text": "Los créditos normalmente se añaden tras la confirmación correcta del pago. Si su pago se completó pero los créditos no se entregaron, póngase en contacto con [support@staryield.net](mailto:support@staryield.net) indicando los detalles de su transacción."
        }
      ]
    },
    {
      "id": "credit-pack-refunds",
      "n": "4",
      "title": "Reembolsos de paquetes de créditos",
      "blocks": [
        {
          "type": "p",
          "text": "Puede solicitar un reembolso dentro de los 14 días naturales siguientes a la compra original, con sujeción a las siguientes reglas:"
        },
        {
          "type": "h4",
          "id": "refund-unused-packs",
          "title": "Paquetes totalmente sin usar:"
        },
        {
          "type": "p",
          "text": "Si no se ha utilizado ninguno de los créditos comprados ni promocionales, puede solicitar el reembolso íntegro del importe realmente pagado."
        },
        {
          "type": "h4",
          "id": "refund-partial-packs",
          "title": "Paquetes parcialmente usados:"
        },
        {
          "type": "p",
          "text": "Puede solicitar el reembolso de la parte comprada no utilizada que sea elegible."
        },
        {
          "type": "callout",
          "text": "Importe del reembolso = precio real del paquete pagado − valor de los créditos comprados ya utilizados."
        },
        {
          "type": "p",
          "text": "El valor por crédito es igual al precio realmente pagado dividido entre el número de créditos comprados incluidos originalmente. Los créditos comprados se consideran consumidos antes que los créditos de bonificación concedidos por separado. Los reembolsos no pueden superar el importe pagado."
        },
        {
          "type": "h4",
          "id": "refund-completed-readings",
          "title": "Tiempo de lectura completado:"
        },
        {
          "type": "p",
          "text": "Los créditos consumidos en lecturas completadas, por lo general, no son reembolsables por el mero hecho de haber cambiado de opinión o de no estar satisfecho. Esto no afecta a las soluciones por problemas técnicos o de facturación comprobados ni a los reembolsos exigidos por la ley."
        },
        {
          "type": "h4",
          "id": "refund-right-of-withdrawal",
          "title": "Derecho de desistimiento (EEE, Reino Unido y Suiza):"
        },
        {
          "type": "p",
          "text": "Si reside en el Espacio Económico Europeo, el Reino Unido o Suiza, puede tener el derecho legal de desistir de una compra de contenido digital en un plazo de 14 días sin necesidad de justificación. Al pagar, le pedimos que acepte que entreguemos sus créditos de inmediato; una vez añadidos a su saldo, el derecho de desistimiento respecto de ese paquete finaliza. Los paquetes sin usar pueden seguir reembolsándose conforme a esta política. Consulte [Derecho de desistimiento en los Términos de uso](/terms#right-of-withdrawal)."
        }
      ]
    },
    {
      "id": "welcome-pack-and-promotions",
      "n": "5",
      "title": "Paquete de bienvenida y promociones",
      "blocks": [
        {
          "type": "p",
          "text": "Los reembolsos del paquete de bienvenida y de las promociones se calculan sobre el importe con descuento realmente pagado, no sobre el valor estándar o anunciado de los créditos."
        },
        {
          "type": "p",
          "text": "Es posible que la elegibilidad para una promoción no se restablezca tras un reembolso cuando ello permitiría un uso duplicado de una oferta de un solo uso."
        }
      ]
    },
    {
      "id": "bonus-and-promotional-credits",
      "n": "6",
      "title": "Créditos de bonificación y promocionales",
      "blocks": [
        {
          "type": "p",
          "text": "Los créditos de bonificación, gratuitos, de recomendación, de fidelidad y de cortesía no tienen valor en efectivo propio, no pueden canjearse por dinero y no son reembolsables de forma independiente, salvo que la ley lo exija."
        },
        {
          "type": "h4",
          "id": "refund-free-minutes",
          "title": "Minutos gratuitos:"
        },
        {
          "type": "p",
          "text": "Los minutos de lectura gratuitos son promocionales, tanto si proceden de la oferta de registro (Sección 2) como del programa de referidos o de otra promoción. Solo pueden usarse para consultas por chat en vivo en Staryield y se usan antes que cualquier Crédito de su saldo. No tienen valor en efectivo y no pueden reembolsarse, canjearse por dinero o Créditos, venderse ni transferirse a otra cuenta, salvo que la ley lo exija."
        },
        {
          "type": "p",
          "text": "El tiempo de consulta cubierto por minutos gratuitos no implica ningún pago, por lo que no hay nada que reembolsar en dinero. Los minutos gratuitos usados en una consulta no reducen el importe reembolsable de un paquete de créditos, porque solo se descuentan los créditos comprados ya utilizados (Sección 4). Si algo salió mal en una consulta en la que se usaron minutos gratuitos, puede igualmente ponerse en contacto con nosotros (Sección 8); cualquier compensación de cortesía que ofrezcamos no es un reembolso en efectivo."
        },
        {
          "type": "h4",
          "id": "refund-referral-rewards",
          "title": "Minutos de recompensa por referidos:"
        },
        {
          "type": "p",
          "text": "Los minutos obtenidos al invitar a amigos ([Términos de uso, Sección 4.20](/terms#referral-program)) son minutos gratuitos y siguen las reglas anteriores. Una recompensa se añade a su cuenta poco después de que su amigo cumpla las condiciones; hasta entonces, una recompensa pendiente no puede usarse, reembolsarse ni canjearse. Una vez añadidos los minutos, un reembolso o una disputa de pago posteriores del amigo que invitó no los modifican, y cambiar, pausar o terminar el programa no se los quita. Antes de añadir una recompensa, podemos retenerla o rechazarla si creemos razonablemente que incumple las reglas del programa o nuestros Términos. Si suspendemos o cerramos una cuenta por abusar del programa, sus recompensas pendientes y sus minutos gratuitos pueden perderse."
        },
        {
          "type": "h4",
          "id": "refund-creator-minutes",
          "title": "Minutos de un código de creador y minutos para socios:"
        },
        {
          "type": "p",
          "text": "Los minutos de bonificación añadidos con el código de un creador ([Términos de uso, Sección 4.21.2](/terms#creator-bonus-minutes)) son minutos gratuitos y siguen las reglas anteriores: no son reembolsables de forma independiente, no tienen valor en efectivo y no pueden canjearse por dinero ni por Créditos, y los minutos de bonificación que queden cuando su cuenta se cierre definitivamente se pierden, como los demás minutos gratuitos. Los minutos de bonificación obtenidos incumpliendo los [Términos de uso](/terms#creator-abuse) pueden retirarse. El tiempo de consulta que los creadores reciben de nosotros como consultas para socios es gratuito y no es una compra, por lo que no hay nada que reembolsar."
        }
      ]
    },
    {
      "id": "technical-problems-and-incorrect-charges",
      "n": "7",
      "title": "Problemas técnicos y cargos incorrectos",
      "blocks": [
        {
          "type": "p",
          "text": "Póngase en contacto con nosotros cuanto antes ante cargos duplicados o no autorizados, deducciones incorrectas, créditos que faltan, interrupciones de la plataforma o servicios no prestados."
        },
        {
          "type": "p",
          "text": "Indique el identificador de la transacción, la fecha y hora aproximadas, el nombre del asesor y una descripción del problema. No envíe el número completo de su tarjeta ni su código de seguridad."
        },
        {
          "type": "p",
          "text": "Tras la revisión, podremos corregir su saldo, restablecer créditos, prestar un servicio sustitutivo o emitir un reembolso, según corresponda."
        }
      ]
    },
    {
      "id": "concerns-about-a-reading",
      "n": "8",
      "title": "Inquietudes sobre una lectura",
      "blocks": [
        {
          "type": "p",
          "text": "Las lecturas psíquicas son subjetivas y no se garantizan predicciones ni resultados concretos."
        },
        {
          "type": "p",
          "text": "Si algo salió mal, póngase en contacto con [support@staryield.net](mailto:support@staryield.net), preferiblemente dentro de las 48 horas, indicando el nombre del asesor, la fecha de la sesión y los detalles. Revisaremos las inquietudes planteadas de buena fe y podremos ofrecer asistencia, un ajuste del servicio o créditos de cortesía. Los créditos de cortesía no son reembolsos en efectivo."
        }
      ]
    },
    {
      "id": "requesting-a-refund",
      "n": "9",
      "title": "Solicitar un reembolso",
      "blocks": [
        {
          "type": "p",
          "text": "Escriba a [support@staryield.net](mailto:support@staryield.net) con el asunto «Refund Request». Incluya:"
        },
        {
          "type": "ul",
          "items": [
            "Nombre y correo electrónico de registro",
            "Fecha de compra",
            "Nombre del paquete e importe pagado",
            "Identificador de la transacción o del recibo",
            "Saldo restante aproximado",
            "Motivo de la solicitud",
            "Detalles técnicos o de la sesión que sean pertinentes"
          ]
        },
        {
          "type": "p",
          "text": "Nuestro objetivo es acusar recibo de las solicitudes en un plazo de 2 días hábiles."
        }
      ]
    },
    {
      "id": "approved-refunds",
      "n": "10",
      "title": "Reembolsos aprobados",
      "blocks": [
        {
          "type": "p",
          "text": "Los reembolsos aprobados se devuelven al método de pago original siempre que sea posible. Nuestro objetivo es enviarlos en un plazo de 5 días hábiles tras la aprobación. Es posible que su banco o proveedor de pagos necesite tiempo adicional para contabilizarlos."
        },
        {
          "type": "p",
          "text": "Reembolsos con tarjeta. El reembolso de un pago con tarjeta se devuelve a la tarjeta original a través de Stripe. Lo enviamos a Stripe en un plazo de 5 días hábiles tras su aprobación y, después, su banco puede tardar entre 5 y 10 días hábiles más en mostrarlo en su extracto. Por cada reembolso emitimos una nota de crédito, que encontrará en su cuenta junto a la factura original."
        },
        {
          "type": "p",
          "text": "Los reembolsos se realizan, por lo general, en la moneda de la compra original. Las entidades financieras externas controlan sus propios plazos de contabilización y la conversión de divisas."
        },
        {
          "type": "p",
          "text": "Si llegó a través de un creador. El reembolso o la devolución de cargo de un pago anula la comisión que el creador ganó por ese pago. Es un asunto entre Staryield y el creador: no cambia el importe que le reembolsamos, las reglas de esta política ni sus derechos, y al creador no se le dice que usted pidió un reembolso ni llega a saber quién es usted."
        }
      ]
    },
    {
      "id": "payment-disputes",
      "n": "11",
      "title": "Disputas de pago",
      "blocks": [
        {
          "type": "p",
          "text": "Puede ponerse en contacto con nosotros primero para que le ayudemos a resolver rápidamente un problema de facturación. Hacerlo es opcional y no limita su derecho a contactar con su banco o proveedor de pagos."
        },
        {
          "type": "p",
          "text": "Su extracto puede mostrar las compras como STARYIELD MEDIA LLC."
        },
        {
          "type": "p",
          "text": "Mientras haya una disputa de pago abierta, los Créditos sin usar comprados con el pago disputado pueden congelarse y las nuevas compras pausarse, tal como se indica en nuestros [Términos de uso](/terms#chargebacks-and-payment-disputes). Un pago en disputa no puede reembolsarse además: respondemos a la disputa."
        },
        {
          "type": "p",
          "text": "Si el emisor de su tarjeta o Stripe nos avisa de que un pago podría ser fraudulento, podemos reembolsarlo de inmediato a la tarjeta original y revisar su cuenta. También se emite una nota de crédito por ese reembolso."
        }
      ]
    },
    {
      "id": "account-closure",
      "n": "12",
      "title": "Cierre de la cuenta",
      "blocks": [
        {
          "type": "p",
          "text": "Para solicitar el cierre de la cuenta, póngase en contacto con [support@staryield.net](mailto:support@staryield.net). Si le quedan créditos, contacte con nosotros antes del cierre para que le expliquemos las opciones disponibles. El cierre de la cuenta no elimina los derechos de reembolso aplicables."
        },
        {
          "type": "p",
          "text": "Los minutos gratuitos, incluidos los minutos de recompensa por referidos, no se reembolsan ni se pagan en dinero cuando se cierra una cuenta. Cuando el cierre se hace definitivo ([Términos de uso, Sección 3.6](/terms#account-deletion)), se pierden los minutos gratuitos que queden en la cuenta y las recompensas por referidos aún no añadidas. Esto no afecta a los derechos de reembolso de los paquetes de créditos comprados descritos en esta política."
        }
      ]
    },
    {
      "id": "policy-updates",
      "n": "13",
      "title": "Actualizaciones de la política",
      "blocks": [
        {
          "type": "p",
          "text": "Podemos actualizar esta política por requisitos operativos, legales o de procesamiento de pagos. Los cambios sustanciales no eliminarán con carácter retroactivo los derechos vinculados a una compra anterior, salvo que lo exija la ley o que el cambio ofrezca una solución más favorable."
        }
      ]
    },
    {
      "id": "contact-us",
      "n": "14",
      "title": "Contacto",
      "blocks": [
        {
          "type": "p",
          "text": "Escríbanos a través de la [Página de contacto](/contact) o a [support@staryield.net](mailto:support@staryield.net)."
        },
        {
          "type": "p",
          "text": "El soporte está disponible 24/7. Respondemos en un plazo de 1 a 2 días."
        },
        {
          "type": "button",
          "label": "Contactar con soporte",
          "href": "/contact"
        }
      ]
    }
  ],
  "policy": {
    "actions": [
      {
        "label": "Contactar con soporte",
        "href": "/contact"
      },
      {
        "label": "Ver precios",
        "href": "/pricing"
      }
    ],
    "related": {
      "title": "Enlaces relacionados:",
      "links": [
        {
          "label": "Términos del servicio",
          "href": "/terms"
        },
        {
          "label": "Política de privacidad",
          "href": "/privacy"
        },
        {
          "label": "Precios y créditos",
          "href": "/pricing"
        }
      ]
    },
    "breadcrumb": {
      "home": "Inicio",
      "current": "Política de reembolso"
    }
  }
};

export default content;
