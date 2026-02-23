<script>
import axios from "axios"

export default {
  data() {
    return {
      deliveries: [],
      error: null,
      motoboyId: 1
    }
  },

  methods: {

    async fetchDeliveries() {
      try {
        const response = await axios.get("http://localhost:8080/deliveries")
        this.deliveries = response.data
      } catch (err) {
        this.error = "Erro ao buscar entregas"
        console.error(err)
      }
    },

    async updateStatus(deliveryId, newStatus) {
      try {
        await axios.post("http://localhost:8080/deliveries/update-status", {
          delivery_id: deliveryId,
          motoboy_id: this.motoboyId,
          new_status: newStatus
        })

        this.fetchDeliveries()

      } catch (err) {
        alert("Erro ao atualizar status")
        console.error(err)
      }
    }

  },

  mounted() {
    this.fetchDeliveries()
  }
}
</script>

<template>
  <div style="padding:40px;font-family:Arial;">
    <h1>🚀 Sistema Profissional de Entregas</h1>

    <div v-if="error" style="color:red;">
      {{ error }}
    </div>

    <div v-if="deliveries.length === 0">
      Nenhuma entrega encontrada.
    </div>

    <div v-for="delivery in deliveries"
         :key="delivery.id"
         style="border:1px solid #ccc;padding:20px;margin-bottom:15px;border-radius:10px;">

      <p><strong>ID:</strong> {{ delivery.id }}</p>
      <p><strong>Status:</strong> {{ delivery.status }}</p>
      <p><strong>Valor:</strong> R$ {{ delivery.value }}</p>

      <!-- OPEN -->
      <button v-if="delivery.status === 'open'"
              @click="updateStatus(delivery.id, 'accepted')">
        Aceitar
      </button>

      <!-- ACCEPTED -->
      <button v-if="delivery.status === 'accepted'"
              @click="updateStatus(delivery.id, 'picked_up')">
        Retirei no Estabelecimento
      </button>

      <!-- PICKED UP -->
      <button v-if="delivery.status === 'picked_up'"
              @click="updateStatus(delivery.id, 'arrived')">
        Cheguei no Cliente
      </button>

      <!-- ARRIVED -->
      <button v-if="delivery.status === 'arrived'"
              @click="updateStatus(delivery.id, 'delivered')">
        Pedido Entregue
      </button>

      <!-- DELIVERED -->
      <button v-if="delivery.status === 'delivered'"
              @click="updateStatus(delivery.id, 'completed')">
        Finalizar Entrega
      </button>

      <!-- COMPLETED -->
      <span v-if="delivery.status === 'completed'"
            style="color:green;font-weight:bold;">
        ✔ Entrega Finalizada
      </span>

    </div>
  </div>
</template>