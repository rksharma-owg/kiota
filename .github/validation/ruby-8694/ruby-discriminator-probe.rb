require File.expand_path("models/models", ARGV.fetch(0))

text_node = Struct.new(:get_string_value)
parse_node = Struct.new(:value) do
  def get_child_node(key)
    raise "Expected the discriminator's wire name" unless key == "@odata.type"

    value
  end
end
models = Repro::Models
entity = models::Entity
{ "#test.child0000" => "Child0000", "#test.child0511" => "Child0511",
  "#test.child0512" => "Child0512", "#test.child2999" => "Child2999",
  "#test.unknown" => "Entity", nil => "Entity" }.each do |value, expected|
  node = value.nil? ? parse_node.new(nil) : parse_node.new(text_node.new(value))
  actual = entity.create_from_discriminator_value(node).class.name
  raise "Expected #{expected} for #{value.inspect}, got #{actual}" unless actual == "Repro::Models::#{expected}"
end

raise "An unmatched class was loaded eagerly" unless models.autoload?(:Child0500)

puts "Passed first, boundary, last, unknown, missing, and lazy-load checks."
