# Mais de um Minecraft no mesmo host

Uma **instância** reúne um ID, um perfil, os arquivos do jogo e um mundo. Uma **geração** é uma versão desses arquivos. Uma **unidade systemd** é um serviço do sistema que pode usar uma cópia independente.

| Decisão | Sessão local | Serviço systemd |
| --- | --- | --- |
| Onde iniciar | `hub play` ou `hub switch aventura` | `hub services` ou `hub start aventura` após implantação |
| Onde ficam os dados | Consulte `hub path aventura` | `/srv/crias/minecraft/aventura` |
| Onde ver logs | **l** no painel local | `hub logs aventura boot` |
| Ao fechar o painel | Encerra as JVMs locais | O serviço continua sob o systemd |
| Depois de reiniciar o host | Abra uma nova sessão | Depende de habilitação no host |
| Qual cópia proteger | Backup da instância local | Backup do mundo do serviço |

## Alternar ou jogar em paralelo

Crie cada instância com `hub install` e um ID diferente. Em `hub play`, **m** alterna os modos. No exclusivo, iniciar outra instância pode parar a atual. No simultâneo, o Hub confere os recursos e as portas dos servidores. Evite iniciar dois processos sobre o mesmo mundo.

Para operar por texto, abra `hub session`. Use `start aventura` para iniciar ou trocar e `parallel criativo` para solicitar uma segunda JVM. A sessão mantém o catálogo bloqueado. Para sair, use `quit` e acompanhe o encerramento.

## Passar para o systemd

Pare os jogos locais e faça um backup. O fluxo abaixo descreve uma **primeira implantação** no Arch. Para uma unidade existente, confira seu estado antes de qualquer alteração.

1. [Gerar o perfil e revisar a unidade](hub-arch.md#conta-e-serviço-no-arch). A instalação cria a conta e as definições, deixando o serviço parado.
2. [Transferir a primeira cópia](hub-arch.md#transferir-a-primeira-cópia) para o destino vazio. Use o mesmo perfil e confira o hash do ZIP.
3. [Confirmar a primeira partida](hub-arch.md#primeira-partida-supervisionada). Confira `hub status aventura`, teste a entrada e valide o mundo.
4. Decida separadamente se deseja habilitar o serviço no boot. O perfil gerado usa `Restart=no`. Confira o estado com `systemctl is-enabled minecraft@aventura.service`.

O nome da unidade é global. Dois catálogos com o mesmo ID apontam para o mesmo serviço. Quando o Hub detecta a unidade carregada, a partida local desse ID fica bloqueada mesmo se o serviço estiver parado. **O catálogo e o serviço não sincronizam os mundos.**
